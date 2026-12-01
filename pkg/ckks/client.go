package ckks

import (
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/util"
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	"github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

type ClientCrypto struct {
	keyset    Keyset
	decryptor rlwe.Decryptor
	ServerCrypto
}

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

func (cc ClientCrypto) Keyset() Keyset {
	return cc.keyset
}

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
