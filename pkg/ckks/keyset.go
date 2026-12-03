package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// PublicKeyset is the public half of a Keyset: the public key and the
// relinearization key. It is what a client gives the server, which can then
// encrypt values and evaluate on ciphertexts but never decrypt them.
type PublicKeyset struct {
	profile Profile
	pk      PublicKey
	rlk     RelinKey
}

type serializedPublicKeyset struct {
	Profile Profile `json:"profile"`
	PK      []byte  `json:"pk"`
	RLK     []byte  `json:"rlk"`
}

// Profile returns the profile the keys belong to.
func (pks PublicKeyset) Profile() Profile {
	return pks.profile
}

// PK returns the public (encryption) key.
func (pks PublicKeyset) PK() PublicKey {
	return pks.pk
}

// RLK returns the relinearization key used by ciphertext multiplication.
func (pks PublicKeyset) RLK() RelinKey {
	return pks.rlk
}

// Validate checks that both keys are well formed for the profile. It returns
// nil, or an error wrapping ErrInvalidPublicKeyset together with the failing
// key's error.
func (pks PublicKeyset) Validate() error {
	pkErr := pks.PK().Validate()
	rlkErr := pks.RLK().Validate()

	totalErr := errors.Join(pkErr, rlkErr)
	if totalErr != nil {
		return errors.Join(totalErr, ErrInvalidPublicKeyset)
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and both keys; read it back with
// UnmarshalBinary. Errors wrap ErrSerialization.
func (pks PublicKeyset) MarshalBinary() ([]byte, error) {
	payload, err := pks.toPayload()
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err = encoder.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return buffer.Bytes(), nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the output of
// MarshalBinary. Malformed input returns an error wrapping
// ErrInvalidPublicKeyset.
func (pks *PublicKeyset) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedPublicKeyset
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	err = pks.fromPayload(payload)
	if err != nil {
		return err
	}

	return nil
}

// MarshalJSON implements json.Marshaler. The output is
// {"profile": name, "pk": base64, "rlk": base64}. Errors wrap ErrSerialization.
func (pks PublicKeyset) MarshalJSON() ([]byte, error) {
	payload, err := pks.toPayload()
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler for the output of MarshalJSON.
// Malformed input returns an error wrapping ErrInvalidPublicKeyset.
func (pks *PublicKeyset) UnmarshalJSON(data []byte) error {
	var payload serializedPublicKeyset
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	err = pks.fromPayload(payload)
	if err != nil {
		return err
	}

	return nil
}

func (pks PublicKeyset) toPayload() (serializedPublicKeyset, error) {
	pkBin, err := pks.pk.value.MarshalBinary()
	if err != nil {
		return serializedPublicKeyset{}, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	rlkBin, err := pks.rlk.value.MarshalBinary()
	if err != nil {
		return serializedPublicKeyset{}, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return serializedPublicKeyset{
		Profile: pks.profile,
		PK:      pkBin,
		RLK:     rlkBin,
	}, nil
}

func (pks *PublicKeyset) fromPayload(payload serializedPublicKeyset) error {
	var pk rlwe.PublicKey
	err := decodePublicKey(payload.Profile, payload.PK, &pk)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	var rlk rlwe.RelinearizationKey
	err = decodeRelinKey(payload.Profile, payload.RLK, &rlk)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	pks.profile = payload.Profile
	pks.pk = PublicKey{profile: payload.Profile, value: pk}
	pks.rlk = RelinKey{profile: payload.Profile, value: rlk}

	return nil
}

// Keyset is a full CKKS key set: secret key, public key and relinearization
// key, all of one profile. It belongs to the client and must never be sent to
// the server; send ExportPublic instead.
//
// Create one with Profile.GenKeys or Profile.NewKeyset.
type Keyset struct {
	profile Profile
	sk      SecretKey
	pk      PublicKey
	rlk     RelinKey
}

type serializedKeyset struct {
	Profile Profile `json:"profile"`
	SK      []byte  `json:"sk"`
	PK      []byte  `json:"pk"`
	RLK     []byte  `json:"rlk"`
}

// Profile returns the profile the keys belong to.
func (ks Keyset) Profile() Profile {
	return ks.profile
}

// SK returns the secret (decryption) key.
func (ks Keyset) SK() SecretKey {
	return ks.sk
}

// PK returns the public (encryption) key.
func (ks Keyset) PK() PublicKey {
	return ks.pk
}

// RLK returns the relinearization key.
func (ks Keyset) RLK() RelinKey {
	return ks.rlk
}

const skvalmaxerr = 0.001

var skvalprobe = []float64{1, 1, 1, 1}

// Validate checks that each key is well formed and that the three keys belong
// together, by encrypting, squaring and decrypting a probe value. It returns
// nil, or an error wrapping ErrInvalidKeyset.
func (ks Keyset) Validate() error {
	skErr := ks.SK().Validate()
	pkErr := ks.PK().Validate()
	rlkErr := ks.RLK().Validate()

	totalErr := errors.Join(skErr, pkErr, rlkErr)
	if totalErr != nil {
		return errors.Join(totalErr, ErrInvalidKeyset)
	}

	encoder := ckks.NewEncoder(ks.profile.params)
	encryptor := ckks.NewEncryptor(ks.profile.params, &ks.pk.value)
	evaluator := ckks.NewEvaluator(ks.profile.params, rlwe.NewMemEvaluationKeySet(&ks.rlk.value))
	decryptor := ckks.NewDecryptor(ks.profile.params, &ks.sk.value)

	pt := ckks.NewPlaintext(ks.profile.params, 1)
	err := encoder.Encode(skvalprobe, pt)
	if err != nil {
		return fmt.Errorf("%w: failed key relation verification", ErrInvalidKeyset)
	}

	ct, err := encryptor.EncryptNew(pt)
	if err != nil {
		return fmt.Errorf("%w: failed key relation verification", ErrInvalidKeyset)
	}

	err = evaluator.MulRelin(ct, ct, ct)
	if err != nil {
		return fmt.Errorf("%w: failed key relation verification", ErrInvalidKeyset)
	}

	dt := decryptor.DecryptNew(ct)

	result := make([]float64, len(skvalprobe))
	err = encoder.Decode(dt, result)
	if err != nil {
		return fmt.Errorf("%w: failed key relation verification", ErrInvalidKeyset)
	}

	for i := range skvalprobe {
		if math.Abs(result[i]-skvalprobe[i]) > skvalmaxerr {
			return fmt.Errorf("%w: keys do not match", ErrInvalidKeyset)
		}
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and all three keys, secret key included.
// Errors wrap ErrSerialization.
func (ks Keyset) MarshalBinary() ([]byte, error) {
	payload, err := ks.toPayload()
	if err != nil {
		return nil, err
	}

	var buffer bytes.Buffer
	encoder := gob.NewEncoder(&buffer)

	err = encoder.Encode(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return buffer.Bytes(), nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler for the output of
// MarshalBinary. Malformed input returns an error wrapping ErrInvalidKeyset.
func (ks *Keyset) UnmarshalBinary(data []byte) error {
	buffer := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buffer)

	var payload serializedKeyset
	err := decoder.Decode(&payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	err = ks.fromPayload(payload)
	if err != nil {
		return err
	}

	return nil
}

// MarshalJSON implements json.Marshaler. The output is
// {"profile": name, "sk": base64, "pk": base64, "rlk": base64}, secret key
// included. Errors wrap ErrSerialization.
func (ks Keyset) MarshalJSON() ([]byte, error) {
	payload, err := ks.toPayload()
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return data, nil
}

// UnmarshalJSON implements json.Unmarshaler for the output of MarshalJSON.
// Malformed input returns an error wrapping ErrInvalidKeyset.
func (ks *Keyset) UnmarshalJSON(data []byte) error {
	var payload serializedKeyset
	err := json.Unmarshal(data, &payload)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	err = ks.fromPayload(payload)
	if err != nil {
		return err
	}

	return nil
}

func (ks Keyset) toPayload() (serializedKeyset, error) {
	skBin, err := ks.sk.value.MarshalBinary()
	if err != nil {
		return serializedKeyset{}, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	pkBin, err := ks.pk.value.MarshalBinary()
	if err != nil {
		return serializedKeyset{}, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	rlkBin, err := ks.rlk.value.MarshalBinary()
	if err != nil {
		return serializedKeyset{}, fmt.Errorf("%w: %w", ErrSerialization, err)
	}

	return serializedKeyset{
		Profile: ks.profile,
		SK:      skBin,
		PK:      pkBin,
		RLK:     rlkBin,
	}, nil
}

func (ks *Keyset) fromPayload(payload serializedKeyset) error {
	var sk rlwe.SecretKey
	err := decodeSecretKey(payload.Profile, payload.SK, &sk)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	var pk rlwe.PublicKey
	err = decodePublicKey(payload.Profile, payload.PK, &pk)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	var rlk rlwe.RelinearizationKey
	err = decodeRelinKey(payload.Profile, payload.RLK, &rlk)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	ks.profile = payload.Profile
	ks.sk = SecretKey{profile: payload.Profile, value: sk}
	ks.pk = PublicKey{profile: payload.Profile, value: pk}
	ks.rlk = RelinKey{profile: payload.Profile, value: rlk}

	return nil
}

// ExportPublic returns the public key and relinearization key without the
// secret key: the part that is safe to send to the server.
func (ks Keyset) ExportPublic() PublicKeyset {
	return PublicKeyset{
		profile: ks.Profile(),
		pk:      ks.PK(),
		rlk:     ks.RLK(),
	}
}

// ExportSecret returns the secret key. It is the same as SK.
func (k Keyset) ExportSecret() SecretKey {
	return k.SK()
}

// GenKeys generates a fresh random Keyset for the profile. The error is
// always nil; it is kept for API stability.
func (profile Profile) GenKeys() (Keyset, error) {
	kgen := ckks.NewKeyGenerator(profile.params)
	sk := kgen.GenSecretKeyNew()
	pk := kgen.GenPublicKeyNew(sk)
	rlk := kgen.GenRelinearizationKeyNew(sk)

	return Keyset{
		profile: profile,
		sk:      SecretKey{profile: profile, value: *sk},
		pk:      PublicKey{profile: profile, value: *pk},
		rlk:     RelinKey{profile: profile, value: *rlk},
	}, nil
}

// NewPublicKeyset assembles and validates a public keyset from the raw
// serialization of its public key and relinearization key (the two blobs a
// client sends when activating an account). Blobs that have the structure of
// a secret key are rejected with ErrPrivateKeyMaterial.
func (p Profile) NewPublicKeyset(pk, rlk []byte) (PublicKeyset, error) {
	var pks PublicKeyset

	err := pks.fromPayload(serializedPublicKeyset{Profile: p, PK: pk, RLK: rlk})
	if err != nil {
		return PublicKeyset{}, err
	}

	err = pks.Validate()
	if err != nil {
		return PublicKeyset{}, err
	}

	return pks, nil
}

// Parts returns the raw serialization of the public key and the
// relinearization key, the inverse of Profile.NewPublicKeyset.
func (pks PublicKeyset) Parts() (pk, rlk []byte, err error) {
	payload, err := pks.toPayload()
	if err != nil {
		return nil, nil, err
	}

	return payload.PK, payload.RLK, nil
}

// NewKeyset assembles and validates a full keyset from the raw serialization
// of its secret key, public key and relinearization key.
func (p Profile) NewKeyset(sk, pk, rlk []byte) (Keyset, error) {
	var ks Keyset

	err := ks.fromPayload(serializedKeyset{Profile: p, SK: sk, PK: pk, RLK: rlk})
	if err != nil {
		return Keyset{}, err
	}

	err = ks.Validate()
	if err != nil {
		return Keyset{}, err
	}

	return ks, nil
}

// Parts returns the raw serialization of the secret key, public key and
// relinearization key, the inverse of Profile.NewKeyset. The result contains
// the secret key: it is meant for tests and benchmarks that need the
// library-level objects.
func (ks Keyset) Parts() (sk, pk, rlk []byte, err error) {
	payload, err := ks.toPayload()
	if err != nil {
		return nil, nil, nil, err
	}

	return payload.SK, payload.PK, payload.RLK, nil
}
