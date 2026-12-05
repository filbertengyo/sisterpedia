package ckks

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"sync"

	"github.com/filbertengyo/sisterpedia/pkg/util"
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/ring"
	"github.com/tuneinsight/lattigo/v6/ring/ringqp"
	ckks "github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// Lattigo's deserializers allocate slices whose length is read from the
// input, so feeding them untrusted bytes can trigger huge allocations. Before
// calling UnmarshalBinary we therefore check that a blob has exactly the
// binary structure (all length prefixes and flags) of an object of the
// expected kind for the profile. The structure is learned from two
// serializations of a template whose coefficients are filled with two
// different patterns: bytes that differ are coefficient data, bytes that are
// equal are structure.
//
// The same check recognizes a serialized secret key, so a payload that
// carries one in a public field is rejected with ErrPrivateKeyMaterial.

type shape struct {
	size     int
	tmpl     []byte
	ranges   [][2]int // [start, end) byte ranges that must equal tmpl
	skipFrom int      // metadata region not compared (ciphertexts only)
	skipTo   int
}

func (s *shape) matches(b []byte) bool {
	if s == nil || len(b) != s.size {
		return false
	}

	for _, r := range s.ranges {
		start, end := r[0], r[1]
		if start < s.skipTo && end > s.skipFrom { // overlaps the skipped region
			if start < s.skipFrom && !bytes.Equal(b[start:s.skipFrom], s.tmpl[start:s.skipFrom]) {
				return false
			}

			if end > s.skipTo && !bytes.Equal(b[s.skipTo:end], s.tmpl[s.skipTo:end]) {
				return false
			}

			continue
		}

		if !bytes.Equal(b[start:end], s.tmpl[start:end]) {
			return false
		}
	}

	return true
}

func buildShape(a, b []byte, skipFrom, skipTo int) (*shape, error) {
	if len(a) != len(b) {
		return nil, errors.New("template serializations differ in length")
	}

	s := &shape{size: len(a), tmpl: a, skipFrom: skipFrom, skipTo: skipTo}
	start := -1

	for i := range a {
		if a[i] == b[i] {
			if start < 0 {
				start = i
			}
		} else if start >= 0 {
			s.ranges = append(s.ranges, [2]int{start, i})
			start = -1
		}
	}

	if start >= 0 {
		s.ranges = append(s.ranges, [2]int{start, len(a)})
	}

	return s, nil
}

func fillPoly(p ring.Poly, v uint64) {
	for i := range p.Coeffs {
		for j := range p.Coeffs[i] {
			p.Coeffs[i][j] = v
		}
	}
}

func fillQP(p ringqp.Poly, v uint64) {
	fillPoly(p.Q, v)
	fillPoly(p.P, v)
}

func fillEvaluationKey(evk *rlwe.EvaluationKey, v uint64) {
	for i := range evk.Value {
		for j := range evk.Value[i] {
			for k := range evk.Value[i][j] {
				fillQP(evk.Value[i][j][k], v)
			}
		}
	}
}

const (
	patternA = 0x0101010101010101
	patternB = 0x0202020202020202
)

func shapeOf(fill func(v uint64), marshal func() ([]byte, error), skipFrom, skipTo int) (*shape, error) {
	fill(patternA)

	a, err := marshal()
	if err != nil {
		return nil, err
	}

	fill(patternB)

	b, err := marshal()
	if err != nil {
		return nil, err
	}

	return buildShape(a, b, skipFrom, skipTo)
}

type shapes struct {
	sk  *shape
	pk  *shape
	rlk *shape
	glk []*shape       // by key index -> shape (Galois element is structure)
	ct  map[int]*shape // by binary size -> shape (degree-1 ciphertext)
	lvl map[int]int    // by binary size -> level
}

var shapeCache sync.Map // profile name -> *shapes

func (p Profile) shapes() (*shapes, error) {
	if p.name == "" {
		return nil, ErrInvalidProfile
	}

	if v, ok := shapeCache.Load(p.name); ok {
		return v.(*shapes), nil
	}

	params := p.params
	s := &shapes{ct: map[int]*shape{}, lvl: map[int]int{}}

	var err error

	sk := rlwe.NewSecretKey(params)

	s.sk, err = shapeOf(func(v uint64) { fillQP(sk.Value, v) }, sk.MarshalBinary, 0, 0)
	if err != nil {
		return nil, err
	}

	pk := rlwe.NewPublicKey(params)

	s.pk, err = shapeOf(func(v uint64) {
		for i := range pk.Value {
			fillQP(pk.Value[i], v)
		}
	}, pk.MarshalBinary, 0, 0)
	if err != nil {
		return nil, err
	}

	rlk := rlwe.NewRelinearizationKey(params)

	s.rlk, err = shapeOf(func(v uint64) { fillEvaluationKey(&rlk.EvaluationKey, v) }, rlk.MarshalBinary, 0, 0)
	if err != nil {
		return nil, err
	}

	for _, galEl := range galoisElements(p) {
		gk := rlwe.NewGaloisKey(params)
		gk.GaloisElement = galEl

		sh, err := shapeOf(func(v uint64) { fillEvaluationKey(&gk.EvaluationKey, v) }, gk.MarshalBinary, 0, 0)
		if err != nil {
			return nil, err
		}

		s.glk = append(s.glk, sh)
	}

	for level := 0; level <= params.MaxLevel(); level++ {
		ct := ckks.NewCiphertext(params, 1, level)
		metaEnd := 1 + ct.MetaData.BinarySize()

		sh, err := shapeOf(func(v uint64) {
			for i := range ct.Value {
				fillPoly(ct.Value[i], v)
			}
		}, ct.MarshalBinary, 1, metaEnd)
		if err != nil {
			return nil, err
		}

		s.ct[sh.size] = sh
		s.lvl[sh.size] = level
	}

	actual, _ := shapeCache.LoadOrStore(p.name, s)

	return actual.(*shapes), nil
}

// guard converts a panic inside Lattigo deserialization into an error.
func guard(f func() error) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = fmt.Errorf("deserialization panicked: %v", r)
		}
	}()

	return f()
}

var errWrongShape = util.NewError("not an object of the expected kind for this profile")

func decodeSecretKey(p Profile, b []byte, dst *rlwe.SecretKey) error {
	s, err := p.shapes()
	if err != nil {
		return err
	}

	if !s.sk.matches(b) {
		return errWrongShape
	}

	return guard(func() error { return dst.UnmarshalBinary(b) })
}

func decodePublicKey(p Profile, b []byte, dst *rlwe.PublicKey) error {
	s, err := p.shapes()
	if err != nil {
		return err
	}

	if s.sk.matches(b) {
		return ErrPrivateKeyMaterial
	}

	if !s.pk.matches(b) {
		return errWrongShape
	}

	return guard(func() error { return dst.UnmarshalBinary(b) })
}

func decodeRelinKey(p Profile, b []byte, dst *rlwe.RelinearizationKey) error {
	s, err := p.shapes()
	if err != nil {
		return err
	}

	if s.sk.matches(b) {
		return ErrPrivateKeyMaterial
	}

	if !s.rlk.matches(b) {
		return errWrongShape
	}

	return guard(func() error { return dst.UnmarshalBinary(b) })
}

func decodeGaloisKey(p Profile, index int, b []byte, dst *rlwe.GaloisKey) error {
	s, err := p.shapes()
	if err != nil {
		return err
	}

	if s.sk.matches(b) {
		return ErrPrivateKeyMaterial
	}

	if index < 0 || index >= len(s.glk) || !s.glk[index].matches(b) {
		return errWrongShape
	}

	return guard(func() error { return dst.UnmarshalBinary(b) })
}

func decodeAnyGaloisKey(p Profile, b []byte, dst *rlwe.GaloisKey) error {
	s, err := p.shapes()
	if err != nil {
		return err
	}

	if s.sk.matches(b) {
		return ErrPrivateKeyMaterial
	}

	for index, sh := range s.glk {
		if sh.matches(b) {
			return decodeGaloisKey(p, index, b, dst)
		}
	}

	return errWrongShape
}

// decodeCiphertext loads a degree-1 ciphertext after a structural check and
// verifies that its level, form, dimensions and scale fit the profile.
func decodeCiphertext(p Profile, b []byte, dst *rlwe.Ciphertext) error {
	s, err := p.shapes()
	if err != nil {
		return err
	}

	if s.sk.matches(b) {
		return ErrPrivateKeyMaterial
	}

	sh, ok := s.ct[len(b)]
	if !ok || !sh.matches(b) {
		return errWrongShape
	}

	err = guard(func() error { return dst.UnmarshalBinary(b) })
	if err != nil {
		return err
	}

	switch {
	case dst.MetaData == nil || dst.Degree() != 1 || dst.Level() != s.lvl[len(b)]:
		return util.NewError("unexpected degree or level")
	case !dst.IsNTT || dst.IsMontgomery:
		return util.NewError("ciphertext must be in NTT, non-Montgomery form")
	case dst.LogDimensions != p.params.LogMaxDimensions():
		return util.NewError("unexpected slot dimensions")
	}

	l2 := dst.Scale.Log2()
	if math.IsNaN(l2) || math.IsInf(l2, 0) || l2 < 1 || l2 > 200 {
		return util.NewError("invalid scale")
	}

	return nil
}

// LooksLikePrivateKey reports whether data is a serialized secret key, either
// wrapped in this package's envelope (SecretKey.MarshalBinary) or as the raw
// library serialization of any known profile. It lets the server tell a
// client that put its secret key into a ciphertext field (secret_key_rejected)
// from one that sent garbage (invalid_payload).
func LooksLikePrivateKey(data []byte) bool {
	var sk SecretKey

	if sk.UnmarshalBinary(data) == nil {
		return true
	}

	for _, p := range Profiles() {
		s, err := p.shapes()
		if err == nil && s.sk.matches(data) {
			return true
		}
	}

	return false
}
