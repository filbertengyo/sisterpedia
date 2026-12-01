package ckks

import (
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/util"
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

type ServerCrypto struct {
	pks       PublicKeyset
	encoder   ckks.Encoder
	encryptor rlwe.Encryptor
}

func (pks PublicKeyset) NewServerCrypto() (ServerCrypto, error) {
	encoder := *ckks.NewEncoder(pks.Profile().params)
	encryptor := *ckks.NewEncryptor(pks.Profile().params, &pks.pk.value)

	return ServerCrypto{
		pks:       pks,
		encoder:   encoder,
		encryptor: encryptor,
	}, nil
}

func (sc ServerCrypto) PublicKeyset() PublicKeyset {
	return sc.pks
}

func (sc ServerCrypto) EncryptScalar(value float64) (Ciphertext, error) {
	level := sc.PublicKeyset().Profile().params.MaxLevel()
	return sc.EncryptScalarAt(value, level)
}

func (sc ServerCrypto) EncryptVector(values []float64) (Ciphertext, error) {
	level := sc.PublicKeyset().Profile().params.MaxLevel()
	return sc.EncryptVectorAt(values, level)
}

func (sc ServerCrypto) EncryptScalarAt(value float64, level int) (Ciphertext, error) {
	return sc.EncryptVectorAt([]float64{value}, level)
}

func (sc ServerCrypto) EncryptVectorAt(values []float64, level int) (Ciphertext, error) {
	params := sc.PublicKeyset().Profile().params
	if len(values) > params.MaxSlots() {
		return Ciphertext{}, util.NewEmbeddedError("vector is longer than the available slots", ErrInvalidArgument)
	}

	if level < 0 || level > params.MaxLevel() {
		return Ciphertext{}, util.NewEmbeddedError("level is out of range", ErrInvalidArgument)
	}

	plaintext := ckks.NewPlaintext(sc.PublicKeyset().Profile().params, level)
	err := sc.encoder.Encode(values, plaintext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEncryption, err)
	}

	ciphertext, err := sc.encryptor.EncryptNew(plaintext)
	if err != nil {
		return Ciphertext{}, fmt.Errorf("%w: %w", ErrEncryption, err)
	}

	return Ciphertext{
		profile: sc.PublicKeyset().Profile(),
		value:   *ciphertext,
	}, nil
}

func (sc ServerCrypto) Verify(ciphertext Ciphertext) error {
	if ciphertext.Profile().Name() != sc.PublicKeyset().Profile().Name() {
		return util.NewEmbeddedError("ciphertext profile does not match keyset profile", ErrInvalidCiphertext)
	}

	return nil
}
