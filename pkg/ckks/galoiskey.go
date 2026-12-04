package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

// GaloisKey is one CKKS rotation (Galois) key of a profile. A keyset holds
// Profile.GaloisKeyCount of them; the i-th rotates the slots left by 2^i
// positions. The server needs them to sum the slots of a ciphertext.
type GaloisKey struct {
	profile Profile
	value   rlwe.GaloisKey
}

type serializedGaloisKey struct {
	Profile   Profile
	GaloisKey []byte
}

// Profile returns the profile the key belongs to.
func (gk GaloisKey) Profile() Profile {
	return gk.profile
}

// Rotation returns the number of slots the key rotates left by (a power of
// two below 2^Profile.GaloisKeyCount), or -1 if the key's Galois element is
// not one the profile uses.
func (gk GaloisKey) Rotation() int {
	index := galoisKeyIndex(gk.profile, gk.value.GaloisElement)
	if index < 0 {
		return -1
	}

	return 1 << index
}

// Validate checks that the key has the exact shape the profile expects and
// that it rotates by one of the profile's rotations. It returns nil or an
// error wrapping ErrInvalidGaloisKey.
func (gk GaloisKey) Validate() error {
	params := gk.Profile().params
	key := gk.value

	if galoisKeyIndex(gk.profile, key.GaloisElement) < 0 {
		return ErrInvalidGaloisKey
	}

	if key.NthRoot != params.RingQ().NthRoot() {
		return ErrInvalidGaloisKey
	}

	target := rlwe.NewGaloisKey(params)

	if key.BaseTwoDecomposition != target.BaseTwoDecomposition {
		return ErrInvalidGaloisKey
	}

	if len(key.Value) != len(target.Value) {
		return ErrInvalidGaloisKey
	}

	for i := range target.Value {
		if len(key.Value[i]) != len(target.Value[i]) {
			return ErrInvalidGaloisKey
		}

		for j := range target.Value[i] {
			if len(key.Value[i][j]) != len(target.Value[i][j]) {
				return ErrInvalidGaloisKey
			}

			for k := range key.Value[i][j] {
				err := validatePolyQP(key.Value[i][j][k], params)
				if err != nil {
					return fmt.Errorf("%w: %w", ErrInvalidGaloisKey, err)
				}
			}
		}
	}

	compressed := target.Degree() == 0
	hasSeed := key.Seed != nil

	if compressed != hasSeed {
		return ErrInvalidGaloisKey
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and the key. Errors wrap ErrSerialization.
func (gk GaloisKey) MarshalBinary() ([]byte, error) {
	payload, err := gk.toPayload()
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err = encoder.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return buffer.Bytes(), nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the output of
// MarshalBinary. Malformed input returns an error wrapping ErrInvalidGaloisKey.
func (gk *GaloisKey) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedGaloisKey
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidGaloisKey, err)
	}

	return gk.fromPayload(payload)
}

// MarshalJSON implements json.Marshaler. The output is
// {"Profile": name, "GaloisKey": base64}. Errors wrap ErrSerialization.
func (gk GaloisKey) MarshalJSON() ([]byte, error) {
	payload, err := gk.toPayload()
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler for the output of MarshalJSON.
// Malformed input returns an error wrapping ErrInvalidGaloisKey.
func (gk *GaloisKey) UnmarshalJSON(data []byte) error {
	var payload serializedGaloisKey
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidGaloisKey, err)
	}

	return gk.fromPayload(payload)
}

func (gk GaloisKey) toPayload() (serializedGaloisKey, error) {
	galoisKey, err := gk.value.MarshalBinary()
	if err != nil {
		return serializedGaloisKey{}, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return serializedGaloisKey{
		Profile:   gk.Profile(),
		GaloisKey: galoisKey,
	}, nil
}

func (gk *GaloisKey) fromPayload(payload serializedGaloisKey) error {
	var value rlwe.GaloisKey
	err := decodeAnyGaloisKey(payload.Profile, payload.GaloisKey, &value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidGaloisKey, err)
	}

	gk.profile = payload.Profile
	gk.value = value

	return nil
}

func galoisElements(p Profile) []uint64 {
	elements := make([]uint64, p.galoisKeyCount)
	for i := range elements {
		elements[i] = p.params.GaloisElement(1 << i)
	}

	return elements
}

func galoisKeyIndex(p Profile, galEl uint64) int {
	for i, element := range galoisElements(p) {
		if element == galEl {
			return i
		}
	}

	return -1
}

func galoisKeyValues(gks []GaloisKey) []*rlwe.GaloisKey {
	values := make([]*rlwe.GaloisKey, len(gks))
	for i := range gks {
		values[i] = &gks[i].value
	}

	return values
}
