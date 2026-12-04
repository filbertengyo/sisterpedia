package ckks

import (
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/util"
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// Evaluator computes on ciphertexts without decrypting them. Every method
// returns a new ciphertext and leaves its inputs unchanged. Inputs must be of
// the evaluator's profile, otherwise the error wraps ErrInvalidCiphertext.
//
// The Full variants take two ciphertexts, the Partial variants a ciphertext and
// a plain vector applied slot by slot, and the Single variants a ciphertext and
// a plain constant applied to slot 0 only (the same as a Partial call with a
// one-element vector). Multiplications rescale their result,
// which costs one level; at level 0 they fail with ErrExhausted. Rotate and
// InnerSum move values between slots with the rotation keys and cost no level.
//
// Create one with ServerCrypto.NewEvaluator.
type Evaluator struct {
	sc        ServerCrypto
	evaluator ckks.Evaluator
}

// NewEvaluator returns an Evaluator that uses sc's relinearization key and
// rotation keys.
func (sc ServerCrypto) NewEvaluator() Evaluator {
	params := sc.PublicKeyset().Profile().params
	evks := rlwe.NewMemEvaluationKeySet(&sc.pks.rlk.value, galoisKeyValues(sc.pks.gks)...)
	evaluator := ckks.NewEvaluator(params, evks)

	return Evaluator{
		sc:        sc,
		evaluator: *evaluator,
	}
}

// ServerCrypto returns the ServerCrypto this Evaluator was made from.
func (e Evaluator) ServerCrypto() ServerCrypto {
	return e.sc
}

// AddFull returns Enc(a + b). If the levels differ, the higher input is first
// brought down to the lower one, which is also the result's level.
func (e Evaluator) AddFull(a Ciphertext, b Ciphertext) (Ciphertext, error) {
	c1, c2, err := e.fullTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.AddNew(&c1, &c2)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

// AddPartial returns Enc(a[i] + b[i]) for each slot i. b may be shorter than
// the slot count (missing entries count as 0) but not longer
// (ErrInvalidArgument). The level is unchanged.
func (e Evaluator) AddPartial(a Ciphertext, b []float64) (Ciphertext, error) {
	c, _, err := e.partialTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.AddNew(&c, b)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

// AddSingle returns a with the constant b added to slot 0; the other slots are
// unchanged. The level is unchanged.
func (e Evaluator) AddSingle(a Ciphertext, b float64) (Ciphertext, error) {
	c, _, err := e.singleTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.AddNew(&c, []float64{b})
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

// SubFull returns Enc(a - b). Levels are aligned as in AddFull.
func (e Evaluator) SubFull(a Ciphertext, b Ciphertext) (Ciphertext, error) {
	c1, c2, err := e.fullTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.SubNew(&c1, &c2)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

// SubPartial returns Enc(a[i] - b[i]) for each slot i. Length rules are as in
// AddPartial. The level is unchanged.
func (e Evaluator) SubPartial(a Ciphertext, b []float64) (Ciphertext, error) {
	c, _, err := e.partialTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.SubNew(&c, b)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

// SubSingle returns a with the constant b subtracted from slot 0; the other
// slots are unchanged. The level is unchanged.
func (e Evaluator) SubSingle(a Ciphertext, b float64) (Ciphertext, error) {
	c, _, err := e.singleTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.SubNew(&c, []float64{b})
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	return e.encode(*ciphertext), nil
}

// MulFull returns Enc(a * b), relinearized and rescaled. Levels are aligned as
// in AddFull, and the result is one level lower than that.
func (e Evaluator) MulFull(a Ciphertext, b Ciphertext) (Ciphertext, error) {
	c1, c2, err := e.fullTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.MulRelinNew(&c1, &c2)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	err = e.evaluator.Rescale(ciphertext, ciphertext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrExhausted, err)
	}

	return e.encode(*ciphertext), nil
}

// MulPartial returns Enc(a[i] * b[i]) for each slot i, rescaled (one level
// lower than a). Length rules are as in AddPartial.
func (e Evaluator) MulPartial(a Ciphertext, b []float64) (Ciphertext, error) {
	c, _, err := e.partialTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.MulRelinNew(&c, b)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	err = e.evaluator.Rescale(ciphertext, ciphertext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrExhausted, err)
	}

	return e.encode(*ciphertext), nil
}

// MulSingle returns a with slot 0 multiplied by the constant b, rescaled (one
// level lower than a). The other slots are multiplied by 0. Use MulPartial to
// scale several slots.
func (e Evaluator) MulSingle(a Ciphertext, b float64) (Ciphertext, error) {
	c, _, err := e.singleTransform(a, b)
	if err != nil {
		return Ciphertext{}, err
	}

	ciphertext, err := e.evaluator.MulRelinNew(&c, []float64{b})
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
	}

	err = e.evaluator.Rescale(ciphertext, ciphertext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrExhausted, err)
	}

	return e.encode(*ciphertext), nil
}

// Rotate returns ciphertext a with its slots rotated left by k positions: slot i of the
// result holds slot (i + k) mod Slots() of a. k must be in
// [0, 2^Profile.GaloisKeyCount). Any other k returns
// ErrInvalidArgument. The level and scale are unchanged.
func (e Evaluator) Rotate(a Ciphertext, k int) (Ciphertext, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return Ciphertext{}, err
	}

	if k < 0 || k >= 1<<e.sc.pks.profile.galoisKeyCount {
		return Ciphertext{}, util.NewEmbeddedError("rotation is out of range of the rotation keys", ErrInvalidArgument)
	}

	result := *a.value.CopyNew()
	for bit := 0; k>>bit != 0; bit++ {
		if k&(1<<bit) == 0 {
			continue
		}

		err = e.evaluator.Rotate(&result, 1<<bit, &result)
		if err != nil {
			return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}
	}

	return e.encode(result), nil
}

// InnerSum returns a ciphertext whose slot 0 holds the sum of slots 0 to n-1
// of a. n must be a power of two no larger than 2^Profile.GaloisKeyCount
// (otherwise ErrInvalidArgument); it takes log2(n) rotations and additions.
func (e Evaluator) InnerSum(a Ciphertext, n int) (Ciphertext, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return Ciphertext{}, err
	}

	if n < 1 || n > 1<<e.sc.pks.profile.galoisKeyCount || n&(n-1) != 0 {
		return Ciphertext{}, util.NewEmbeddedError("n must be a power of two covered by the rotation keys", ErrInvalidArgument)
	}

	result := *a.value.CopyNew()
	rotated := ckks.NewCiphertext(e.sc.pks.profile.params, result.Degree(), result.Level())
	for step := 1; step < n; step <<= 1 {
		err = e.evaluator.Rotate(&result, step, rotated)
		if err != nil {
			return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}

		err = e.evaluator.Add(&result, rotated, &result)
		if err != nil {
			return Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}
	}

	return e.encode(result), nil
}

func (e Evaluator) fullTransform(a Ciphertext, b Ciphertext) (rlwe.Ciphertext, rlwe.Ciphertext, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return rlwe.Ciphertext{}, rlwe.Ciphertext{}, err
	}

	err = e.ServerCrypto().Verify(b)
	if err != nil {
		return rlwe.Ciphertext{}, rlwe.Ciphertext{}, err
	}

	c1 := a.value
	c2 := b.value
	if c1.Level() > c2.Level() {
		c1 = *c1.CopyNew()

		err = e.evaluator.SetScale(&c1, c2.Scale)
		if err != nil {
			return rlwe.Ciphertext{}, rlwe.Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}

		diff := c1.Level() - c2.Level()
		e.evaluator.DropLevel(&c1, diff)
	} else if c1.Level() < c2.Level() {
		c2 = *c2.CopyNew()

		err = e.evaluator.SetScale(&c2, c1.Scale)
		if err != nil {
			return rlwe.Ciphertext{}, rlwe.Ciphertext{}, fmt.Errorf("%w: %w", ErrEvaluation, err)
		}

		diff := c2.Level() - c1.Level()
		e.evaluator.DropLevel(&c2, diff)
	}

	return c1, c2, nil
}

func (e Evaluator) partialTransform(a Ciphertext, b []float64) (rlwe.Ciphertext, []float64, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return rlwe.Ciphertext{}, nil, err
	}

	if len(b) > e.sc.pks.profile.params.MaxSlots() {
		return rlwe.Ciphertext{}, nil, ErrInvalidArgument
	}

	return a.value, b, nil
}

func (e Evaluator) singleTransform(a Ciphertext, b float64) (rlwe.Ciphertext, float64, error) {
	err := e.ServerCrypto().Verify(a)
	if err != nil {
		return rlwe.Ciphertext{}, 0, err
	}

	return a.value, b, nil
}

func (e Evaluator) encode(c rlwe.Ciphertext) Ciphertext {
	return Ciphertext{
		profile: e.sc.pks.profile,
		value:   c,
	}
}
