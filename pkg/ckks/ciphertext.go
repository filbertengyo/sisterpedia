package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

type Ciphertext struct {
	profile Profile
	value   rlwe.Ciphertext
}

type serializedCiphertext struct {
	Profile    Profile `json:"profile"`
	Ciphertext []byte  `json:"ciphertext"`
}

func (c Ciphertext) Profile() Profile {
	return c.profile
}

func (c Ciphertext) Level() int {
	return c.value.Level()
}

func (c Ciphertext) Log2Scale() float64 {
	return c.value.LogScale()
}

func (c Ciphertext) Describe() string {
	return fmt.Sprintf("ciphertext of level %d and log2 scale %f", c.Level(), c.Log2Scale())
}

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
