package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

// PublicKey is the CKKS encryption key of one profile.
type PublicKey struct {
	profile Profile
	value   rlwe.PublicKey
}

type serializedPublicKey struct {
	Profile   Profile `json:"profile"`
	PublicKey []byte  `json:"publicKey"`
}

// Profile returns the profile the key belongs to.
func (pk PublicKey) Profile() Profile {
	return pk.profile
}

// Validate checks that the key is well formed for its profile. It returns nil
// or an error wrapping ErrInvalidPublicKey.
func (pk PublicKey) Validate() error {
	params := pk.Profile().params
	key := pk.value

	if len(key.Value) < 2 {
		return ErrInvalidPublicKey
	}

	for i := range key.Value {
		err := validatePolyQP(key.Value[i], params)
		if err != nil {
			return fmt.Errorf("%w: %w", ErrInvalidPublicKey, err)
		}
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and the key. Errors wrap ErrSerialization.
func (pk PublicKey) MarshalBinary() ([]byte, error) {
	publicKey, err := pk.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedPublicKey{
		Profile:   pk.Profile(),
		PublicKey: publicKey,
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
// MarshalBinary. Malformed input returns an error wrapping ErrInvalidPublicKey.
func (pk *PublicKey) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedPublicKey
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKey, err)
	}

	pk.profile = payload.Profile
	err = decodePublicKey(payload.Profile, payload.PublicKey, &pk.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKey, err)
	}

	return nil
}

// MarshalJSON implements json.Marshaler. The output is
// {"profile": name, "publicKey": base64}. Errors wrap ErrSerialization.
func (pk PublicKey) MarshalJSON() ([]byte, error) {
	publicKey, err := pk.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedPublicKey{
		Profile:   pk.Profile(),
		PublicKey: publicKey,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler for the output of MarshalJSON.
// Malformed input returns an error wrapping ErrInvalidPublicKey.
func (pk *PublicKey) UnmarshalJSON(data []byte) error {
	var payload serializedPublicKey
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKey, err)
	}

	pk.profile = payload.Profile
	err = decodePublicKey(payload.Profile, payload.PublicKey, &pk.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKey, err)
	}

	return nil
}
