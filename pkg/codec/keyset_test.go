package codec

import (
	"testing"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func TestKeysetB64Marshal(t *testing.T) {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		t.Errorf("error when retrieving profile: %v", err)
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error generating keyset: %v", err)
		return
	}

	payload, err := KeysetToB64(keyset)
	if err != nil {
		t.Errorf("error encoding keyset: %v", err)
		return
	}

	reformedKeyset, err := KeysetFromB64(payload)
	if err != nil {
		t.Errorf("error decoding keyset: %v", err)
		return
	}

	reformedPayload, err := KeysetToB64(reformedKeyset)
	if err != nil {
		t.Errorf("error reencoding keyset: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded keyset does not match original")
		return
	}
}

func TestKeysetJSONMarshal(t *testing.T) {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		t.Errorf("error when retrieving profile: %v", err)
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error generating keyset: %v", err)
		return
	}

	payload, err := KeysetToJSON(keyset)
	if err != nil {
		t.Errorf("error encoding keyset: %v", err)
		return
	}

	reformedKeyset, err := KeysetFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding keyset: %v", err)
		return
	}

	reformedPayload, err := KeysetToJSON(reformedKeyset)
	if err != nil {
		t.Errorf("error reencoding keyset: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded keyset does not match original")
		return
	}
}

func TestPublicKeysetB64Marshal(t *testing.T) {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		t.Errorf("error when retrieving profile: %v", err)
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error generating keyset: %v", err)
		return
	}

	publicKeyset := keyset.ExportPublic()

	payload, err := PublicKeysetToB64(publicKeyset)
	if err != nil {
		t.Errorf("error encoding public keyset: %v", err)
		return
	}

	reformedPublicKeyset, err := PublicKeysetFromB64(payload)
	if err != nil {
		t.Errorf("error decoding public keyset: %v", err)
		return
	}

	reformedPayload, err := PublicKeysetToB64(reformedPublicKeyset)
	if err != nil {
		t.Errorf("error reencoding public keyset: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded keyset does not match original")
		return
	}
}

func TestPublicKeysetJSONMarshal(t *testing.T) {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		t.Errorf("error when retrieving profile: %v", err)
		return
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Errorf("error generating keyset: %v", err)
		return
	}

	publicKeyset := keyset.ExportPublic()

	payload, err := PublicKeysetToJSON(publicKeyset)
	if err != nil {
		t.Errorf("error encoding public keyset: %v", err)
		return
	}

	reformedPublicKeyset, err := PublicKeysetFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding public keyset: %v", err)
		return
	}

	reformedPayload, err := PublicKeysetToJSON(reformedPublicKeyset)
	if err != nil {
		t.Errorf("error reencoding public keyset: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded keyset does not match original")
		return
	}
}
