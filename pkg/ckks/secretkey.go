package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

type SecretKey struct {
	profile Profile
	value   rlwe.SecretKey
}

type serializedSecretKey struct {
	Profile   Profile `json:"profile"`
	SecretKey []byte  `json:"secretKey"`
}

func (sk SecretKey) Profile() Profile {
	return sk.profile
}

func (sk SecretKey) Validate() error {
	params := sk.Profile().params
	key := sk.value

	err := validatePolyQP(key.Value, params)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidSecretKey, err)
	}

	return nil
}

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
