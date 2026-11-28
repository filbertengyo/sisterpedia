package ckks

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

func TestPublicKeyBinaryMarshalling(t *testing.T) {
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

	key := keyset.PK()
	payload, err := key.MarshalBinary()
	if err != nil {
		t.Errorf("error while encoding key: %v", err)
		return
	}

	var recastedKey PublicKey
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

func TestPublicKeyJsonMarshalling(t *testing.T) {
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

	key := keyset.PK()
	payload, err := json.Marshal(key)
	if err != nil {
		t.Errorf("error while encoding key: %v", err)
		return
	}

	var recastedKey PublicKey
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

func TestPublicKeyValidation(t *testing.T) {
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

	err = keyset.PK().Validate()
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
	pk := kgen.GenPublicKeyNew(sk)

	keyset.pk.value = *pk

	err = keyset.Validate()
	if err == nil {
		t.Errorf("supposed invalid keyset passed validation")
	}
}
