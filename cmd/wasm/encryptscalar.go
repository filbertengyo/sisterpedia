//go:build js && wasm

package main

import (
	"math"

	"github.com/filbertengyo/sisterpedia/pkg/codec"
)

type encryptScalarArgs struct {
	Ref string
	X   float64
}

func encryptScalar(args encryptScalarArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	if !isFinite(args.X) {
		return nil, newCodedError(codeValueOutOfRange, "value is not finite")
	}

	ciphertext, err := ks.crypto.EncryptScalar(args.X)
	if err != nil {
		return nil, err
	}

	return codec.CiphertextToB64(ciphertext)
}

func isFinite(f float64) bool {
	return !math.IsNaN(f) && !math.IsInf(f, 0)
}
