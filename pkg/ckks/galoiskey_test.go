package ckks

import (
	"bytes"
	"encoding/json"
	"errors"
	"slices"
	"testing"

	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

func genP1Keyset(t *testing.T) (Profile, Keyset) {
	t.Helper()

	profile, err := GetProfile("p1")
	if err != nil {
		t.Fatalf("unexpected error when retrieving profile: %v", err)
	}

	keyset, err := profile.GenKeys()
	if err != nil {
		t.Fatalf("error while generating keys: %v", err)
	}

	return profile, keyset
}

func TestGenKeysGaloisKeys(t *testing.T) {
	for _, profile := range Profiles() {
		keyset, err := profile.GenKeys()
		if err != nil {
			t.Fatalf("%s: error while generating keys: %v", profile.Name(), err)
		}

		gks := keyset.GaloisKeys()
		if len(gks) != profile.GaloisKeyCount() {
			t.Fatalf("%s: got %d galois keys, expected %d", profile.Name(), len(gks), profile.GaloisKeyCount())
		}

		for i, gk := range gks {
			if gk.Rotation() != 1<<i {
				t.Errorf("%s: key %d rotates by %d, expected %d", profile.Name(), i, gk.Rotation(), 1<<i)
			}

			if err := gk.Validate(); err != nil {
				t.Errorf("%s: key %d failed validation: %v", profile.Name(), i, err)
			}
		}

		if err := keyset.Validate(); err != nil {
			t.Errorf("%s: fresh keyset failed validation: %v", profile.Name(), err)
		}

		if err := keyset.ExportPublic().Validate(); err != nil {
			t.Errorf("%s: fresh public keyset failed validation: %v", profile.Name(), err)
		}
	}
}

func TestGaloisKeysAccessorReturnsCopy(t *testing.T) {
	_, keyset := genP1Keyset(t)

	gks := keyset.GaloisKeys()
	gks[0] = GaloisKey{}

	if keyset.GaloisKeys()[0].Rotation() != 1 {
		t.Error("modifying the returned slice changed the keyset")
	}
}

func TestGaloisKeyBinaryMarshalling(t *testing.T) {
	_, keyset := genP1Keyset(t)

	for _, key := range keyset.GaloisKeys() {
		payload, err := key.MarshalBinary()
		if err != nil {
			t.Fatalf("error while encoding key: %v", err)
		}

		var recastedKey GaloisKey
		err = recastedKey.UnmarshalBinary(payload)
		if err != nil {
			t.Fatalf("error while decoding key: %v", err)
		}

		if recastedKey.Rotation() != key.Rotation() {
			t.Errorf("decoded key rotates by %d, expected %d", recastedKey.Rotation(), key.Rotation())
		}

		recastedPayload, err := recastedKey.MarshalBinary()
		if err != nil {
			t.Fatalf("error while reencoding key: %v", err)
		}

		if !bytes.Equal(payload, recastedPayload) {
			t.Errorf("original and reconstructed payloads do not match")
		}
	}
}

func TestGaloisKeyJsonMarshalling(t *testing.T) {
	_, keyset := genP1Keyset(t)

	key := keyset.GaloisKeys()[1]
	payload, err := json.Marshal(key)
	if err != nil {
		t.Fatalf("error while encoding key: %v", err)
	}

	var recastedKey GaloisKey
	err = json.Unmarshal(payload, &recastedKey)
	if err != nil {
		t.Fatalf("error while decoding key: %v", err)
	}

	recastedPayload, err := json.Marshal(recastedKey)
	if err != nil {
		t.Fatalf("error while reencoding key: %v", err)
	}

	if !bytes.Equal(payload, recastedPayload) {
		t.Errorf("original and reconstructed payloads do not match")
	}
}

func TestGaloisKeyUnmarshalRejectsOtherKeys(t *testing.T) {
	_, keyset := genP1Keyset(t)

	var key GaloisKey

	rlk, err := keyset.RLK().MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	// A relinearization key envelope does not decode as a galois key envelope.
	if err := key.UnmarshalBinary(rlk); !errors.Is(err, ErrInvalidGaloisKey) {
		t.Errorf("relinearization key accepted as galois key: %v", err)
	}

	sk, _, _, _, err := keyset.Parts()
	if err != nil {
		t.Fatal(err)
	}

	payload, err := json.Marshal(serializedGaloisKey{Profile: keyset.Profile(), GaloisKey: sk})
	if err != nil {
		t.Fatal(err)
	}

	if err := json.Unmarshal(payload, &key); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("secret key accepted as galois key: %v", err)
	}
}

func TestGaloisKeyValidationRejectsForeignProfile(t *testing.T) {
	_, keyset := genP1Keyset(t)

	injectedProfile, err := GetProfile("p2")
	if err != nil {
		t.Fatalf("unexpected error when retrieving injected profile: %v", err)
	}

	kgen := ckks.NewKeyGenerator(injectedProfile.params)
	sk := kgen.GenSecretKeyNew()
	gk := kgen.GenGaloisKeyNew(injectedProfile.params.GaloisElement(1), sk)

	keyset.gks[0].value = *gk

	if err := keyset.GaloisKeys()[0].Validate(); err == nil {
		t.Error("galois key of another profile passed validation")
	}

	if err := keyset.Validate(); err == nil {
		t.Error("keyset with a galois key of another profile passed validation")
	}
}

func TestKeysetGaloisKeysRoundTrip(t *testing.T) {
	profile, keyset := genP1Keyset(t)

	sk, pk, rlk, gks, err := keyset.Parts()
	if err != nil {
		t.Fatal(err)
	}

	restored, err := profile.NewKeyset(sk, pk, rlk, gks)
	if err != nil {
		t.Fatalf("NewKeyset refused a valid keyset: %v", err)
	}

	_, _, _, restoredGKs, err := restored.Parts()
	if err != nil {
		t.Fatal(err)
	}

	if !slices.EqualFunc(gks, restoredGKs, bytes.Equal) {
		t.Error("galois keys changed in the round trip")
	}

	pkPub, rlkPub, gksPub, err := keyset.ExportPublic().Parts()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := profile.NewPublicKeyset(pkPub, rlkPub, gksPub); err != nil {
		t.Fatalf("NewPublicKeyset refused a valid public keyset: %v", err)
	}

	// JSON envelopes carry the galois keys too.
	data, err := json.Marshal(keyset.ExportPublic())
	if err != nil {
		t.Fatal(err)
	}

	var pks PublicKeyset
	if err := json.Unmarshal(data, &pks); err != nil {
		t.Fatalf("public keyset JSON round trip failed: %v", err)
	}

	if len(pks.GaloisKeys()) != profile.GaloisKeyCount() {
		t.Errorf("public keyset has %d galois keys after JSON round trip, expected %d", len(pks.GaloisKeys()), profile.GaloisKeyCount())
	}
}

func TestKeysetRejectsBadGaloisKeys(t *testing.T) {
	profile, keyset := genP1Keyset(t)

	sk, pk, rlk, gks, err := keyset.Parts()
	if err != nil {
		t.Fatal(err)
	}

	other, err := profile.GenKeys()
	if err != nil {
		t.Fatal(err)
	}

	_, _, _, otherGKs, err := other.Parts()
	if err != nil {
		t.Fatal(err)
	}

	swapped := slices.Clone(gks)
	swapped[0], swapped[1] = swapped[1], swapped[0]

	cases := []struct {
		name string
		gks  [][]byte
	}{
		{"missing", nil},
		{"one short", gks[:len(gks)-1]},
		{"one extra", append(slices.Clone(gks), gks[0])},
		{"out of order", swapped},
		{"relinearization key", append([][]byte{rlk}, gks[1:]...)},
		{"truncated", append([][]byte{gks[0][:len(gks[0])/2]}, gks[1:]...)},
	}

	for _, c := range cases {
		if _, err := profile.NewPublicKeyset(pk, rlk, c.gks); !errors.Is(err, ErrInvalidPublicKeyset) {
			t.Errorf("NewPublicKeyset with %s galois keys: got %v, want ErrInvalidPublicKeyset", c.name, err)
		}

		if _, err := profile.NewKeyset(sk, pk, rlk, c.gks); !errors.Is(err, ErrInvalidKeyset) {
			t.Errorf("NewKeyset with %s galois keys: got %v, want ErrInvalidKeyset", c.name, err)
		}
	}

	if _, err := profile.NewPublicKeyset(pk, rlk, otherGKs); err != nil {
		t.Errorf("NewPublicKeyset refused well formed galois keys: %v", err)
	}

	if _, err := profile.NewKeyset(sk, pk, rlk, otherGKs); !errors.Is(err, ErrInvalidKeyset) {
		t.Errorf("NewKeyset with another keyset's galois keys: got %v, want ErrInvalidKeyset", err)
	}
}
