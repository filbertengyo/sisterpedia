package ckks

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

func TestRelinearizationKeyBinaryMarshalling(t *testing.T) {
	profile, err := GetProfile("p1")
	if err != nil {
		t.Errorf("unexpected error when retrieving profile")
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error while generating keys: %v", err)
		return
	}

	key := keyset.RLK()
	payload, err := key.MarshalBinary()
	if err != nil {
		t.Errorf("error while encoding key: %v", err)
		return
	}

	var recastedKey RelinKey
	err = recastedKey.UnmarshalBinary(payload)
	if err != nil {
		t.Errorf("error while decoding key: %v", err)
		return
	}

	recastedPayload, err := recastedKey.MarshalBinary()
	if err != nil {
		t.Errorf("error while reencoding key: %v", err)
		return
	}

	if !bytes.Equal(payload, recastedPayload) {
		t.Errorf("original and reconstructed payloads do not match")
	}
}

func TestRelinearizationKeyJsonMarshalling(t *testing.T) {
	profile, err := GetProfile("p1")
	if err != nil {
		t.Errorf("unexpected error when retrieving profile")
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error while generating keys: %v", err)
		return
	}

	key := keyset.RLK()
	payload, err := json.Marshal(key)
	if err != nil {
		t.Errorf("error while encoding key: %v", err)
		return
	}

	var recastedKey RelinKey
	err = json.Unmarshal(payload, &recastedKey)
	if err != nil {
		t.Errorf("error while decoding key: %v", err)
		return
	}

	recastedPayload, err := json.Marshal(recastedKey)
	if err != nil {
		t.Errorf("error while reencoding key: %v", err)
		return
	}

	if !bytes.Equal(payload, recastedPayload) {
		t.Errorf("original and reconstructed payloads do not match")
	}
}

func TestRelinKeyValidation(t *testing.T) {
	profile, err := GetProfile("p1")
	if err != nil {
		t.Errorf("unexpected error when retrieving profile")
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error while generating keys: %v", err)
		return
	}

	err = keyset.RLK().Validate()
	if err != nil {
		t.Errorf("supposed valid keyset failed validation")
	}

	injectedProfile, err := GetProfile("p2")
	if err != nil {
		t.Errorf("unexpected error when retrieving injected profile")
		return
	}

	kgen := ckks.NewKeyGenerator(injectedProfile.params)
	sk := kgen.GenSecretKeyNew()
	rlk := kgen.GenRelinearizationKeyNew(sk)

	keyset.rlk.value = *rlk

	err = keyset.Validate()
	if err == nil {
		t.Errorf("supposed invalid keyset passed validation")
	}
}
