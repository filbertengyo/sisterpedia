package ckks

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"

	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// PublicKeyset is the public half of a Keyset: the public key, the
// relinearization key and the rotation (Galois) keys. It is what a client
// gives the server, which can then encrypt values and evaluate on ciphertexts
// but never decrypt them.
type PublicKeyset struct {
	profile Profile
	pk      PublicKey
	rlk     RelinKey
	gks     []GaloisKey
}

type serializedPublicKeyset struct {
	Profile Profile  `json:"profile"`
	PK      []byte   `json:"pk"`
	RLK     []byte   `json:"rlk"`
	GKs     [][]byte `json:"gks"`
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

// GaloisKeys returns the rotation keys, Profile.GaloisKeyCount of them; the
// i-th rotates by 2^i slots. The returned slice is a copy.
func (pks PublicKeyset) GaloisKeys() []GaloisKey {
	return slices.Clone(pks.gks)
}

// Validate checks that all keys are well formed for the profile and that the
// profile's rotation keys are all present, in order. It returns nil, or an
// error wrapping ErrInvalidPublicKeyset together with the failing key's error.
func (pks PublicKeyset) Validate() error {
	pkErr := pks.PK().Validate()
	rlkErr := pks.RLK().Validate()
	gkErr := validateGaloisKeys(pks.profile, pks.gks)

	totalErr := errors.Join(pkErr, rlkErr, gkErr)
	if totalErr != nil {
		return errors.Join(totalErr, ErrInvalidPublicKeyset)
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and all keys; read it back with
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
// {"profile": name, "pk": base64, "rlk": base64, "gks": [base64, ...]}.
// Errors wrap ErrSerialization.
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

	gkBins, err := marshalGaloisKeys(pks.gks)
	if err != nil {
		return serializedPublicKeyset{}, err
	}

	return serializedPublicKeyset{
		Profile: pks.profile,
		PK:      pkBin,
		RLK:     rlkBin,
		GKs:     gkBins,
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

	gks, err := unmarshalGaloisKeys(payload.Profile, payload.GKs)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	pks.profile = payload.Profile
	pks.pk = PublicKey{profile: payload.Profile, value: pk}
	pks.rlk = RelinKey{profile: payload.Profile, value: rlk}
	pks.gks = gks

	return nil
}

// Keyset is a full CKKS key set: secret key, public key, relinearization key
// and rotation (Galois) keys, all of one profile. It belongs to the client and
// must never be sent to the server; send ExportPublic instead.
//
// Create one with Profile.GenKeys or Profile.NewKeyset.
type Keyset struct {
	profile Profile
	sk      SecretKey
	pk      PublicKey
	rlk     RelinKey
	gks     []GaloisKey
}

type serializedKeyset struct {
	Profile Profile  `json:"profile"`
	SK      []byte   `json:"sk"`
	PK      []byte   `json:"pk"`
	RLK     []byte   `json:"rlk"`
	GKs     [][]byte `json:"gks"`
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

// GaloisKeys returns the rotation keys, Profile.GaloisKeyCount of them; the
// i-th rotates by 2^i slots. The returned slice is a copy.
func (ks Keyset) GaloisKeys() []GaloisKey {
	return slices.Clone(ks.gks)
}

const skvalmaxerr = 0.001

var skvalprobe = []float64{1, 1, 1, 1}

// Validate checks that each key is well formed and that all keys belong
// together, by encrypting, squaring and decrypting a probe value, then
// rotating a probe vector with every rotation key. It returns nil, or an
// error wrapping ErrInvalidKeyset.
func (ks Keyset) Validate() error {
	skErr := ks.SK().Validate()
	pkErr := ks.PK().Validate()
	rlkErr := ks.RLK().Validate()
	gkErr := validateGaloisKeys(ks.profile, ks.gks)

	totalErr := errors.Join(skErr, pkErr, rlkErr, gkErr)
	if totalErr != nil {
		return errors.Join(totalErr, ErrInvalidKeyset)
	}

	evks := rlwe.NewMemEvaluationKeySet(&ks.rlk.value, galoisKeyValues(ks.gks)...)

	encoder := ckks.NewEncoder(ks.profile.params)
	encryptor := ckks.NewEncryptor(ks.profile.params, &ks.pk.value)
	evaluator := ckks.NewEvaluator(ks.profile.params, evks)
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

	return ks.validateRotations(encoder, encryptor, evaluator, decryptor)
}

func (ks Keyset) validateRotations(encoder *ckks.Encoder, encryptor *rlwe.Encryptor, evaluator *ckks.Evaluator, decryptor *rlwe.Decryptor) error {
	size := 1 << ks.profile.galoisKeyCount
	probe := make([]float64, size)
	for i := range probe {
		probe[i] = float64(i)
	}

	pt := ckks.NewPlaintext(ks.profile.params, ks.profile.params.MaxLevel())
	err := encoder.Encode(probe, pt)
	if err != nil {
		return fmt.Errorf("%w: failed rotation key verification", ErrInvalidKeyset)
	}

	ct, err := encryptor.EncryptNew(pt)
	if err != nil {
		return fmt.Errorf("%w: failed rotation key verification", ErrInvalidKeyset)
	}

	for _, gk := range ks.gks {
		rotation := gk.Rotation()

		rotated, err := evaluator.RotateNew(ct, rotation)
		if err != nil {
			return fmt.Errorf("%w: failed rotation key verification", ErrInvalidKeyset)
		}

		result := make([]float64, size-rotation)
		err = encoder.Decode(decryptor.DecryptNew(rotated), result)
		if err != nil {
			return fmt.Errorf("%w: failed rotation key verification", ErrInvalidKeyset)
		}

		for j := range result {
			if math.Abs(result[j]-probe[j+rotation]) > skvalmaxerr {
				return fmt.Errorf("%w: rotation key for %d slots does not match", ErrInvalidKeyset, rotation)
			}
		}
	}

	return nil
}

// MarshalBinary implements encoding.BinaryMarshaler. The output is a gob
// envelope holding the profile name and all keys, secret key included.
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
// {"profile": name, "sk": base64, "pk": base64, "rlk": base64,
// "gks": [base64, ...]}, secret key included. Errors wrap ErrSerialization.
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

	gkBins, err := marshalGaloisKeys(ks.gks)
	if err != nil {
		return serializedKeyset{}, err
	}

	return serializedKeyset{
		Profile: ks.profile,
		SK:      skBin,
		PK:      pkBin,
		RLK:     rlkBin,
		GKs:     gkBins,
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

	gks, err := unmarshalGaloisKeys(payload.Profile, payload.GKs)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	ks.profile = payload.Profile
	ks.sk = SecretKey{profile: payload.Profile, value: sk}
	ks.pk = PublicKey{profile: payload.Profile, value: pk}
	ks.rlk = RelinKey{profile: payload.Profile, value: rlk}
	ks.gks = gks

	return nil
}

// ExportPublic returns the public key, relinearization key and rotation keys
// without the secret key: the part that is safe to send to the server.
func (ks Keyset) ExportPublic() PublicKeyset {
	return PublicKeyset{
		profile: ks.Profile(),
		pk:      ks.PK(),
		rlk:     ks.RLK(),
		gks:     ks.GaloisKeys(),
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

	gks := make([]GaloisKey, profile.galoisKeyCount)
	for i, gk := range kgen.GenGaloisKeysNew(galoisElements(profile), sk) {
		gks[i] = GaloisKey{profile: profile, value: *gk}
	}

	return Keyset{
		profile: profile,
		sk:      SecretKey{profile: profile, value: *sk},
		pk:      PublicKey{profile: profile, value: *pk},
		rlk:     RelinKey{profile: profile, value: *rlk},
		gks:     gks,
	}, nil
}

// NewPublicKeyset assembles and validates a public keyset from the raw
// serialization of its public key, relinearization key and rotation keys (the
// blobs a client sends when activating an account). gks must hold exactly
// Profile.GaloisKeyCount keys, the i-th rotating by 2^i slots. Blobs that have
// the structure of a secret key are rejected with ErrPrivateKeyMaterial.
func (p Profile) NewPublicKeyset(pk, rlk []byte, gks [][]byte) (PublicKeyset, error) {
	var pks PublicKeyset

	err := pks.fromPayload(serializedPublicKeyset{Profile: p, PK: pk, RLK: rlk, GKs: gks})
	if err != nil {
		return PublicKeyset{}, err
	}

	err = pks.Validate()
	if err != nil {
		return PublicKeyset{}, err
	}

	return pks, nil
}

// Parts returns the raw serialization of the public key, the relinearization
// key and the rotation keys, the inverse of Profile.NewPublicKeyset.
func (pks PublicKeyset) Parts() (pk, rlk []byte, gks [][]byte, err error) {
	payload, err := pks.toPayload()
	if err != nil {
		return nil, nil, nil, err
	}

	return payload.PK, payload.RLK, payload.GKs, nil
}

// NewKeyset assembles and validates a full keyset from the raw serialization
// of its secret key, public key, relinearization key and rotation keys (see
// NewPublicKeyset for the rules on gks).
func (p Profile) NewKeyset(sk, pk, rlk []byte, gks [][]byte) (Keyset, error) {
	var ks Keyset

	err := ks.fromPayload(serializedKeyset{Profile: p, SK: sk, PK: pk, RLK: rlk, GKs: gks})
	if err != nil {
		return Keyset{}, err
	}

	err = ks.Validate()
	if err != nil {
		return Keyset{}, err
	}

	return ks, nil
}

// Parts returns the raw serialization of the secret key, public key,
// relinearization key and rotation keys, the inverse of Profile.NewKeyset.
// The result contains the secret key: it is meant for tests and benchmarks
// that need the library-level objects.
func (ks Keyset) Parts() (sk, pk, rlk []byte, gks [][]byte, err error) {
	payload, err := ks.toPayload()
	if err != nil {
		return nil, nil, nil, nil, err
	}

	return payload.SK, payload.PK, payload.RLK, payload.GKs, nil
}

func validateGaloisKeys(p Profile, gks []GaloisKey) error {
	if len(gks) != p.galoisKeyCount {
		return fmt.Errorf("%w: expected %d keys, got %d", ErrInvalidGaloisKey, p.galoisKeyCount, len(gks))
	}

	elements := galoisElements(p)
	for i, gk := range gks {
		if gk.Profile().Name() != p.Name() || gk.value.GaloisElement != elements[i] {
			return fmt.Errorf("%w: key %d is not the rotation by %d slots", ErrInvalidGaloisKey, i, 1<<i)
		}

		err := gk.Validate()
		if err != nil {
			return err
		}
	}

	return nil
}

func marshalGaloisKeys(gks []GaloisKey) ([][]byte, error) {
	bins := make([][]byte, len(gks))
	for i, gk := range gks {
		bin, err := gk.value.MarshalBinary()
		if err != nil {
			return nil, fmt.Errorf("%w: %w", ErrSerialization, err)
		}

		bins[i] = bin
	}

	return bins, nil
}

func unmarshalGaloisKeys(p Profile, bins [][]byte) ([]GaloisKey, error) {
	if len(bins) != p.galoisKeyCount {
		return nil, fmt.Errorf("%w: expected %d keys, got %d", ErrInvalidGaloisKey, p.galoisKeyCount, len(bins))
	}

	gks := make([]GaloisKey, len(bins))
	for i, bin := range bins {
		var value rlwe.GaloisKey
		err := decodeGaloisKey(p, i, bin, &value)
		if err != nil {
			return nil, fmt.Errorf("%w: key %d: %w", ErrInvalidGaloisKey, i, err)
		}

		gks[i] = GaloisKey{profile: p, value: value}
	}

	return gks, nil
}
