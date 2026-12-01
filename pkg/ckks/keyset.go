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

func (pks PublicKeyset) Profile() Profile {
	return pks.profile
}

func (pks PublicKeyset) PK() PublicKey {
	return pks.pk
}

func (pks PublicKeyset) RLK() RelinKey {
	return pks.rlk
}

func (pks PublicKeyset) Validate() error {
	pkErr := pks.PK().Validate()
	rlkErr := pks.RLK().Validate()

	totalErr := errors.Join(pkErr, rlkErr)
	if totalErr != nil {
		return errors.Join(totalErr, ErrInvalidPublicKeyset)
	}

	return nil
}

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
	err := pk.UnmarshalBinary(payload.PK)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	var rlk rlwe.RelinearizationKey
	err = rlk.UnmarshalBinary(payload.RLK)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidPublicKeyset, err)
	}

	pks.profile = payload.Profile
	pks.pk = PublicKey{profile: payload.Profile, value: pk}
	pks.rlk = RelinKey{profile: payload.Profile, value: rlk}

	return nil
}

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

func (ks Keyset) Profile() Profile {
	return ks.profile
}

func (ks Keyset) SK() SecretKey {
	return ks.sk
}

func (ks Keyset) PK() PublicKey {
	return ks.pk
}

func (ks Keyset) RLK() RelinKey {
	return ks.rlk
}

const skvalmaxerr = 0.001

var skvalprobe = []float64{1, 1, 1, 1}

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
	err := sk.UnmarshalBinary(payload.SK)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	var pk rlwe.PublicKey
	err = pk.UnmarshalBinary(payload.PK)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	var rlk rlwe.RelinearizationKey
	err = rlk.UnmarshalBinary(payload.RLK)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidKeyset, err)
	}

	ks.profile = payload.Profile
	ks.sk = SecretKey{profile: payload.Profile, value: sk}
	ks.pk = PublicKey{profile: payload.Profile, value: pk}
	ks.rlk = RelinKey{profile: payload.Profile, value: rlk}

	return nil
}

func (ks Keyset) ExportPublic() PublicKeyset {
	return PublicKeyset{
		profile: ks.Profile(),
		pk:      ks.PK(),
		rlk:     ks.RLK(),
	}
}

func (k Keyset) ExportSecret() SecretKey {
	return k.SK()
}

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
