package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

// Ciphertext is an encrypted vector of real numbers, tagged with the profile
// it was made with. Produce one with ServerCrypto.EncryptVector (or the
// scalar variants) and read it with ClientCrypto.DecryptVector.
type Ciphertext struct {
	profile Profile
	value   rlwe.Ciphertext
}

type serializedCiphertext struct {
	Profile    Profile `json:"profile"`
	Ciphertext []byte  `json:"ciphertext"`
}

// Profile returns the profile the ciphertext was made with.
func (c Ciphertext) Profile() Profile {
	return c.profile
}

// Level returns how many more multiplications the ciphertext can take. Fresh
// ciphertexts are at Profile().MaxLevel(); each multiplication lowers it by one.
func (c Ciphertext) Level() int {
	return c.value.Level()
}

// Log2Scale returns log2 of the ciphertext's current scale.
func (c Ciphertext) Log2Scale() float64 {
	return c.value.LogScale()
}

// Describe returns a one-line, human-readable summary of the level and scale.
// It reveals nothing about the encrypted values.
func (c Ciphertext) Describe() string {
	return fmt.Sprintf("ciphertext of level %d and log2 scale %f", c.Level(), c.Log2Scale())
}

// Validate checks that the ciphertext is structurally sound for its profile
// (degree, NTT form, level and every coefficient reduced). It returns nil or
// ErrInvalidCiphertext.
func (c Ciphertext) Validate() error {
	if c.value.MetaData == nil || len(c.value.Value) < 2 {
		return ErrInvalidCiphertext
	}

	if c.value.IsNTT != c.Profile().params.NTTFlag() {
		return ErrInvalidCiphertext
	}

	level := c.value.Value[0].Level()
	if level < 0 || level > c.Profile().params.MaxLevelQ() {
		return ErrInvalidCiphertext
	}

	moduli := c.Profile().params.Q()[:level+1]

	for _, p := range c.value.Value {
		err := validatePoly(p, c.Profile().params.N(), moduli)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
		}
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and the library serialization; this is
// the format of every enc_* field in the REST API (after Base64). Errors wrap
// ErrSerialization.
func (c Ciphertext) MarshalBinary() ([]byte, error) {
	ciphertext, err := c.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedCiphertext{
		Profile:    c.Profile(),
		Ciphertext: ciphertext,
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
// MarshalBinary. Malformed input, an unknown profile, an out-of-range scale or a
// secret key in place of a ciphertext returns an error wrapping
// ErrInvalidCiphertext.
func (c *Ciphertext) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedCiphertext
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}

	c.profile = payload.Profile
	err = decodeCiphertext(payload.Profile, payload.Ciphertext, &c.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}

	return nil
}

// MarshalJSON implements json.Marshaler. The output is
// {"profile": name, "ciphertext": base64}. Errors wrap ErrSerialization.
func (c Ciphertext) MarshalJSON() ([]byte, error) {
	ciphertext, err := c.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedCiphertext{
		Profile:    c.Profile(),
		Ciphertext: ciphertext,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler for the output of MarshalJSON.
// Malformed input returns an error wrapping ErrInvalidCiphertext.
func (c *Ciphertext) UnmarshalJSON(data []byte) error {
	var payload serializedCiphertext
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}

	c.profile = payload.Profile
	err = decodeCiphertext(payload.Profile, payload.Ciphertext, &c.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidCiphertext, err)
	}

	return nil
}

// HasDefaultScale reports whether the ciphertext carries exactly the profile's
// default scale. All ciphertexts of the protocol (fresh client inputs,
// balances, totals) keep this exact scale, so additions never mix scales.
func (c Ciphertext) HasDefaultScale() bool {
	return c.value.Scale.Equal(c.Profile().params.DefaultScale())
}

// IsFresh reports whether the ciphertext sits at the profile's top level, as
// every ciphertext produced by encryption does.
func (c Ciphertext) IsFresh() bool {
	return c.Level() == c.Profile().params.MaxLevel()
}
