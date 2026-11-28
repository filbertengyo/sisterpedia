package codec

import (
	"testing"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func TestSecretKeyB64Marshal(t *testing.T) {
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

	secretKey := keyset.SK()

	payload, err := SecretKeyToB64(secretKey)
	if err != nil {
		t.Errorf("error encoding secret key: %v", err)
		return
	}

	reformedSecretKey, err := SecretKeyFromB64(payload)
	if err != nil {
		t.Errorf("error decoding secret key: %v", err)
		return
	}

	reformedPayload, err := SecretKeyToB64(reformedSecretKey)
	if err != nil {
		t.Errorf("error reencoding secret key: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded secret key does not match original")
		return
	}
}

func TestSecretKeyJSONMarshal(t *testing.T) {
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

	secretKey := keyset.SK()

	payload, err := SecretKeyToJSON(secretKey)
	if err != nil {
		t.Errorf("error encoding secret key: %v", err)
		return
	}

	reformedSecretKey, err := SecretKeyFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding secret key: %v", err)
		return
	}

	reformedPayload, err := SecretKeyToJSON(reformedSecretKey)
	if err != nil {
		t.Errorf("error reencoding secret key: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded secret key does not match original")
		return
	}
}

func TestPublicKeyB64Marshal(t *testing.T) {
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

	publicKey := keyset.PK()

	payload, err := PublicKeyToB64(publicKey)
	if err != nil {
		t.Errorf("error encoding public key: %v", err)
		return
	}

	reformedPublicKey, err := PublicKeyFromB64(payload)
	if err != nil {
		t.Errorf("error decoding public key: %v", err)
		return
	}

	reformedPayload, err := PublicKeyToB64(reformedPublicKey)
	if err != nil {
		t.Errorf("error reencoding public key: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded public key does not match original")
		return
	}
}

func TestPublicKeyJSONMarshal(t *testing.T) {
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

	publicKey := keyset.PK()

	payload, err := PublicKeyToJSON(publicKey)
	if err != nil {
		t.Errorf("error encoding public key: %v", err)
		return
	}

	reformedPublicKey, err := PublicKeyFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding public key: %v", err)
		return
	}

	reformedPayload, err := PublicKeyToJSON(reformedPublicKey)
	if err != nil {
		t.Errorf("error reencoding public key: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded public key does not match original")
		return
	}
}

func TestRelinKeyB64Marshal(t *testing.T) {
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

	relinKey := keyset.RLK()

	payload, err := RelinKeyToB64(relinKey)
	if err != nil {
		t.Errorf("error encoding relin key: %v", err)
		return
	}

	reformedRelinKey, err := RelinKeyFromB64(payload)
	if err != nil {
		t.Errorf("error decoding relin key: %v", err)
		return
	}

	reformedPayload, err := RelinKeyToB64(reformedRelinKey)
	if err != nil {
		t.Errorf("error reencoding relin key: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded public key does not match original")
		return
	}
}

func TestRelinKeyJSONMarshal(t *testing.T) {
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

	relinKey := keyset.RLK()

	payload, err := RelinKeyToJSON(relinKey)
	if err != nil {
		t.Errorf("error encoding relin key: %v", err)
		return
	}

	reformedRelinKey, err := RelinKeyFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding relin key: %v", err)
		return
	}

	reformedPayload, err := RelinKeyToJSON(reformedRelinKey)
	if err != nil {
		t.Errorf("error reencoding relin key: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded relin key does not match original")
		return
	}
}
