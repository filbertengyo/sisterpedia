//go:build js && wasm

package main

import "github.com/filbertengyo/sisterpedia/pkg/codec"

type encryptVectorArgs struct {
	Ref    string
	Values []float64
}

func encryptVector(args encryptVectorArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	if len(args.Values) > ks.keyset.Profile().Slots() {
		return nil, newCodedError(codeValueOutOfRange, "vector is longer than the available slots")
	}

	for _, v := range args.Values {
		if !isFinite(v) {
			return nil, newCodedError(codeValueOutOfRange, "value is not finite")
		}
	}

	ciphertext, err := ks.crypto.EncryptVector(args.Values)
	if err != nil {
		return nil, err
	}

	return codec.CiphertextToB64(ciphertext)
}
