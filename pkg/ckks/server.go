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

// EncryptScalarForMul encrypts a constant meant to be multiplied (and then
// rescaled) with a ciphertext sitting at the given level. The constant gets
// the scale of the prime that the rescaling divides by, so the product comes
// back at exactly the default scale instead of drifting by the relative
// difference between that prime and 2^LogDefaultScale (about 1e-7 on p1).
// Without it, subtracting a bill from a balance would mix slightly different
// scales and the error would grow with the size of the balance.
func (sc ServerCrypto) EncryptScalarForMul(value float64, level int) (Ciphertext, error) {
	params := sc.PublicKeyset().Profile().params
	if level < 1 || level > params.MaxLevel() {
		return Ciphertext{}, ErrInvalidArgument
	}

	plaintext := ckks.NewPlaintext(params, level)
	plaintext.Scale = rlwe.NewScale(params.Q()[level])

	err := sc.encoder.Encode([]float64{value}, plaintext)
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
