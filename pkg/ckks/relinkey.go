package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

type RelinKey struct {
	profile Profile
	value   rlwe.RelinearizationKey
}

type serializedRelinKey struct {
	Profile  Profile
	RelinKey []byte
}

func (rlk RelinKey) Profile() Profile {
	return rlk.profile
}

func (rlk RelinKey) Validate() error {
	params := rlk.Profile().params
	key := rlk.value

	target := rlwe.NewRelinearizationKey(params)

	if key.BaseTwoDecomposition != target.BaseTwoDecomposition {
		return ErrInvalidRelinKey
	}

	if len(key.Value) != len(target.Value) {
		return ErrInvalidRelinKey
	}

	for i := range target.Value {
		if len(key.Value[i]) != len(target.Value[i]) {
			return ErrInvalidRelinKey
		}

		for j := range target.Value[i] {
			if len(key.Value[i][j]) != len(target.Value[i][j]) {
				return ErrInvalidRelinKey
			}

			for k := range key.Value[i][j] {
				err := validatePolyQP(key.Value[i][j][k], params)
				if err != nil {
					return fmt.Errorf("%w: %w", ErrInvalidRelinKey, err)
				}
			}
		}
	}

	compressed := target.Degree() == 0
	hasSeed := key.Seed != nil

	if compressed != hasSeed {
		return ErrInvalidRelinKey
	}

	return nil
}

func (rlk RelinKey) MarshalBinary() ([]byte, error) {
	relinKey, err := rlk.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedRelinKey{
		Profile:  rlk.Profile(),
		RelinKey: relinKey,
	}

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err = encoder.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return buffer.Bytes(), nil
}

func (rlk *RelinKey) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedRelinKey
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRelinKey, err)
	}

	rlk.profile = payload.Profile
	err = decodeRelinKey(payload.Profile, payload.RelinKey, &rlk.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRelinKey, err)
	}

	return nil
}

func (rlk RelinKey) MarshalJSON() ([]byte, error) {
	relinKey, err := rlk.value.MarshalBinary()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	payload := serializedRelinKey{
		Profile:  rlk.Profile(),
		RelinKey: relinKey,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

func (rlk *RelinKey) UnmarshalJSON(data []byte) error {
	var payload serializedRelinKey
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRelinKey, err)
	}

	rlk.profile = payload.Profile
	err = decodeRelinKey(payload.Profile, payload.RelinKey, &rlk.value)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidRelinKey, err)
	}

	return nil
}
