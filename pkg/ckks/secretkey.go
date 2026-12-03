package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

// SecretKey is the CKKS decryption key of one profile. It never leaves the
// client: the server rejects any payload that looks like one.
type SecretKey struct {
	profile Profile
	value   rlwe.SecretKey
}

type serializedSecretKey struct {
	Profile   Profile `json:"profile"`
	SecretKey []byte  `json:"secretKey"`
}

// Profile returns the profile the key belongs to.
func (sk SecretKey) Profile() Profile {
	return sk.profile
}

// Validate checks that the key is well formed for its profile. It returns nil
// or an error wrapping ErrInvalidSecretKey.
func (sk SecretKey) Validate() error {
	params := sk.Profile().params
	key := sk.value

	err := validatePolyQP(key.Value, params)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecretKey, err)
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and the key. Errors wrap ErrSerialization.
func (sk SecretKey) MarshalBinary() ([]byte, error) {
	secretKey, err := sk.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedSecretKey{
		Profile:   sk.Profile(),
		SecretKey: secretKey,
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
// MarshalBinary. Malformed input returns an error wrapping ErrInvalidSecretKey.
func (sk *SecretKey) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedSecretKey
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecretKey, err)
	}

	sk.profile = payload.Profile
	err = decodeSecretKey(payload.Profile, payload.SecretKey, &sk.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecretKey, err)
	}

	return nil
}

// MarshalJSON implements json.Marshaler. The output is
// {"profile": name, "secretKey": base64}. Errors wrap ErrSerialization.
func (sk SecretKey) MarshalJSON() ([]byte, error) {
	secretKey, err := sk.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedSecretKey{
		Profile:   sk.Profile(),
		SecretKey: secretKey,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler for the output of MarshalJSON.
// Malformed input returns an error wrapping ErrInvalidSecretKey.
func (sk *SecretKey) UnmarshalJSON(data []byte) error {
	var payload serializedSecretKey
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecretKey, err)
	}

	sk.profile = payload.Profile
	err = decodeSecretKey(payload.Profile, payload.SecretKey, &sk.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecretKey, err)
	}

	return nil
}
