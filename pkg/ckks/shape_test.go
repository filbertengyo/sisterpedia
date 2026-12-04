package ckks

import (
	"bytes"
	"errors"
	"testing"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
)

// rawBlobs returns the raw library serialization of the keys of a fresh p1 keyset.
func rawBlobs(t *testing.T) (p Profile, ks Keyset, sk, pk, rlk []byte, gks [][]byte) {
	t.Helper()

	p, err := GetProfile("p1")
	if err != nil {
		t.Fatal(err)
	}

	ks, err = p.GenKeys()
	if err != nil {
		t.Fatal(err)
	}

	sk, pk, rlk, gks, err = ks.Parts()
	if err != nil {
		t.Fatal(err)
	}

	return p, ks, sk, pk, rlk, gks
}

func TestDecodeRejectsSecretKeyInPublicFields(t *testing.T) {
	p, ks, sk, _, _, _ := rawBlobs(t)

	var pub rlwe.PublicKey
	if err := decodePublicKey(p, sk, &pub); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("secret key as public key: got %v, want ErrPrivateKeyMaterial", err)
	}

	var rlk rlwe.RelinearizationKey
	if err := decodeRelinKey(p, sk, &rlk); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("secret key as relinearization key: got %v, want ErrPrivateKeyMaterial", err)
	}

	var gk rlwe.GaloisKey
	if err := decodeGaloisKey(p, 0, sk, &gk); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("secret key as galois key: got %v, want ErrPrivateKeyMaterial", err)
	}

	var ct rlwe.Ciphertext
	if err := decodeCiphertext(p, sk, &ct); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("secret key as ciphertext: got %v, want ErrPrivateKeyMaterial", err)
	}

	// through the public constructor the error is wrapped but still detectable
	_, _, rlkBin, gkBins, err := ks.Parts()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := p.NewPublicKeyset(sk, rlkBin, gkBins); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("NewPublicKeyset with a secret key: got %v, want ErrPrivateKeyMaterial", err)
	}

	withSecretGK := append([][]byte{sk}, gkBins[1:]...)
	_, pkBin, _, _, err := ks.Parts()
	if err != nil {
		t.Fatal(err)
	}

	if _, err := p.NewPublicKeyset(pkBin, rlkBin, withSecretGK); !errors.Is(err, ErrPrivateKeyMaterial) {
		t.Errorf("NewPublicKeyset with a secret key as galois key: got %v, want ErrPrivateKeyMaterial", err)
	}
}

func TestDecodeRejectsWrongKindAndMalformedBlobs(t *testing.T) {
	p, _, sk, pk, rlk, _ := rawBlobs(t)

	huge := bytes.Clone(pk)
	for i := range 16 {
		huge[i] = 0xFF // absurd length prefixes: must be refused before any allocation
	}

	cases := []struct {
		name string
		blob []byte
	}{
		{"empty", nil},
		{"garbage", []byte("definitely not a key")},
		{"truncated public key", pk[:len(pk)/2]},
		{"relinearization key as public key", rlk},
		{"huge length prefixes", huge},
	}

	for _, c := range cases {
		var pub rlwe.PublicKey
		if err := decodePublicKey(p, c.blob, &pub); err == nil {
			t.Errorf("%s accepted as a public key", c.name)
		}
	}

	var other rlwe.SecretKey
	if err := decodeSecretKey(p, pk, &other); err == nil {
		t.Error("public key accepted as a secret key")
	}

	if err := decodeSecretKey(p, sk, &other); err != nil {
		t.Errorf("valid secret key refused: %v", err)
	}
}

func TestDecodeCiphertextChecksLevelAndScale(t *testing.T) {
	p, ks, _, _, _, _ := rawBlobs(t)

	cc, err := ks.NewClientCrypto()
	if err != nil {
		t.Fatal(err)
	}

	fresh, err := cc.EncryptScalar(1)
	if err != nil {
		t.Fatal(err)
	}

	if !fresh.HasDefaultScale() || !fresh.IsFresh() {
		t.Fatalf("fresh ciphertext: default scale %v, fresh %v", fresh.HasDefaultScale(), fresh.IsFresh())
	}

	// a ciphertext created at a lower level must still load, at that level
	low, err := cc.EncryptScalarAt(1, 0)
	if err != nil {
		t.Fatal(err)
	}

	bin, err := low.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	var back Ciphertext
	if err := back.UnmarshalBinary(bin); err != nil {
		t.Fatalf("level-0 ciphertext does not round-trip: %v", err)
	}

	if back.Level() != 0 || back.Profile().Name() != p.Name() {
		t.Errorf("level %d profile %s after round trip", back.Level(), back.Profile().Name())
	}

	// truncation is refused
	if err := back.UnmarshalBinary(bin[:len(bin)/2]); err == nil {
		t.Error("truncated ciphertext accepted")
	}
}

func TestLooksLikePrivateKey(t *testing.T) {
	_, ks, sk, pk, _, _ := rawBlobs(t)

	envelope, err := ks.SK().MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	pkEnvelope, err := ks.PK().MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}

	for name, blob := range map[string][]byte{"raw secret key": sk, "enveloped secret key": envelope} {
		if !LooksLikePrivateKey(blob) {
			t.Errorf("%s not recognized", name)
		}
	}

	for name, blob := range map[string][]byte{"raw public key": pk, "enveloped public key": pkEnvelope, "garbage": []byte("xyz"), "empty": nil} {
		if LooksLikePrivateKey(blob) {
			t.Errorf("%s taken for a secret key", name)
		}
	}
}

func TestEncryptScalarForMulKeepsDefaultScale(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			p, err := GetProfile(name)
			if err != nil {
				t.Fatal(err)
			}

			ks, err := p.GenKeys()
			if err != nil {
				t.Fatal(err)
			}

			cc, err := ks.NewClientCrypto()
			if err != nil {
				t.Fatal(err)
			}

			ev := cc.NewEvaluator()

			q, err := cc.EncryptScalar(3)
			if err != nil {
				t.Fatal(err)
			}

			c, err := cc.EncryptScalarForMul(12500, q.Level())
			if err != nil {
				t.Fatal(err)
			}

			product, err := ev.MulFull(q, c)
			if err != nil {
				t.Fatal(err)
			}

			if !product.HasDefaultScale() {
				t.Errorf("product scale is 2^%.9f, want exactly 2^%d", product.Log2Scale(), p.LogDefaultScale())
			}

			got, err := cc.DecryptScalar(product)
			if err != nil || got < 37499.999 || got > 37500.001 {
				t.Errorf("3 * 12500 = %.6f (%v)", got, err)
			}

			// the constant must be encrypted at a level that can still be rescaled
			if _, err := cc.EncryptScalarForMul(1, 0); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("level 0: got %v, want ErrInvalidArgument", err)
			}
		})
	}
}
