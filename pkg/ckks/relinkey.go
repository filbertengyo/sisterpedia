package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"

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

func (rlk RelinKey) MarshalBinary() ([]byte, error) {
	relinKey, err := rlk.value.MarshalBinary()
	if err != nil {
		return nil, err
	}

	payload := serializedRelinKey{
		Profile:  rlk.Profile(),
		RelinKey: relinKey,
	}

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err = encoder.Encode(payload)
	if err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

func (rlk *RelinKey) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedRelinKey
	err := decoder.Decode(&payload)
	if err != nil {
		return err
	}

	rlk.profile = payload.Profile
	err = rlk.value.UnmarshalBinary(payload.RelinKey)
	if err != nil {
		return err
	}

	return nil
}

func (rlk RelinKey) MarshalJSON() ([]byte, error) {
	relinKey, err := rlk.value.MarshalBinary()
	if err != nil {
		return nil, err
	}

	payload := serializedRelinKey{
		Profile:  rlk.Profile(),
		RelinKey: relinKey,
	}

	return json.Marshal(payload)
}

func (rlk *RelinKey) UnmarshalJSON(data []byte) error {
	var payload serializedRelinKey
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return err
	}

	rlk.profile = payload.Profile
	err = rlk.value.UnmarshalBinary(payload.RelinKey)
	if err != nil {
		return err
	}

	return nil
}
