package ckks

import (
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/util"
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

// ClientCrypto holds a full Keyset and can decrypt. It embeds ServerCrypto, so
// it can also encrypt and build an Evaluator. Create one with
// Keyset.NewClientCrypto.
type ClientCrypto struct {
	keyset    Keyset
	decryptor rlwe.Decryptor
	ServerCrypto
}

// NewClientCrypto returns a ClientCrypto that encrypts with ks's public key
// and decrypts with its secret key. The error is always nil.
func (ks Keyset) NewClientCrypto() (ClientCrypto, error) {
	encoder := *ckks.NewEncoder(ks.Profile().params)
	encryptor := *ckks.NewEncryptor(ks.Profile().params, &ks.pk.value)
	decryptor := *ckks.NewDecryptor(ks.Profile().params, &ks.sk.value)

	return ClientCrypto{
		keyset:    ks,
		decryptor: decryptor,
		ServerCrypto: ServerCrypto{
			pks:       ks.ExportPublic(),
			encoder:   encoder,
			encryptor: encryptor,
		},
	}, nil
}

// Keyset returns the full key set this ClientCrypto was made from.
func (cc ClientCrypto) Keyset() Keyset {
	return cc.keyset
}

// DecryptScalar decrypts ciphertext and returns its first slot. The value is
// approximate (CKKS error is around 1e-4 here); round it when an integer is
// expected. It fails with ErrInvalidCiphertext if ciphertext is of another
// profile.
func (cc ClientCrypto) DecryptScalar(ciphertext Ciphertext) (float64, error) {
	values, err := cc.DecryptVector(ciphertext, 1)
	if err != nil {
		return 0, err
	}

	if len(values) < 1 {
		return 0, util.NewEmbeddedError("plaintext is shorter than expected", ErrInvalidCiphertext)
	}

	return values[0], nil
}

// DecryptVector decrypts ciphertext and returns its first size slots
// (0 <= size <= Profile.Slots(); otherwise ErrInvalidArgument). Values are
// approximate. It fails with ErrInvalidCiphertext if ciphertext is of another
// profile, or ErrDecryption if decoding fails.
func (cc ClientCrypto) DecryptVector(ciphertext Ciphertext, size int) ([]float64, error) {
	if size < 0 || size > cc.keyset.Profile().params.MaxSlots() {
		return nil, util.NewEmbeddedError("size is out of range", ErrInvalidArgument)
	}

	err := cc.Verify(ciphertext)
	if err != nil {
		return nil, err
	}

	plaintext := cc.decryptor.DecryptNew(&ciphertext.value)

	values := make([]float64, size)
	err = cc.encoder.Decode(plaintext, values)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrDecryption, err)
	}

	return values, nil
}
