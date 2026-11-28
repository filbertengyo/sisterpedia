package codec

import (
	"testing"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func TestCiphertextB64Marshal(t *testing.T) {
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

	clientCrypto, err := keyset.NewClientCrypto()
	if err != nil {
		t.Errorf("error obtaining client crypto: %v", err)
		return
	}

	ciphertext, err := clientCrypto.EncryptScalar(5761)
	if err != nil {
		t.Errorf("error obtaining ciphertext: %v", err)
		return
	}

	payload, err := CiphertextToB64(ciphertext)
	if err != nil {
		t.Errorf("error encoding ciphertext: %v", err)
		return
	}

	reformedCiphertext, err := CiphertextFromB64(payload)
	if err != nil {
		t.Errorf("error decoding ciphertext: %v", err)
		return
	}

	reformedPayload, err := CiphertextToB64(reformedCiphertext)
	if err != nil {
		t.Errorf("error reencoding ciphertext: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded ciphertext does not match original")
		return
	}
}

func TestCiphertextJsonMarshal(t *testing.T) {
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

	clientCrypto, err := keyset.NewClientCrypto()
	if err != nil {
		t.Errorf("error obtaining client crypto: %v", err)
		return
	}

	ciphertext, err := clientCrypto.EncryptScalar(5761)
	if err != nil {
		t.Errorf("error obtaining ciphertext: %v", err)
		return
	}

	payload, err := CiphertextToJSON(ciphertext)
	if err != nil {
		t.Errorf("error encoding ciphertext: %v", err)
		return
	}

	reformedCiphertext, err := CiphertextFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding ciphertext: %v", err)
		return
	}

	reformedPayload, err := CiphertextToJSON(reformedCiphertext)
	if err != nil {
		t.Errorf("error reencoding ciphertext: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded ciphertext does not match original")
		return
	}
}
