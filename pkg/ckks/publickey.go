package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

type PublicKey struct {
	profile Profile
	value   rlwe.PublicKey
}

type serializedPublicKey struct {
	Profile   Profile `json:"profile"`
	PublicKey []byte  `json:"publicKey"`
}

func (pk PublicKey) Profile() Profile {
	return pk.profile
}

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
