//go:build js && wasm

package main

import (
	"encoding/base64"

	"github.com/filbertengyo/sisterpedia/pkg/codec"
)

type ciphertextInfoArgs struct {
	Ciphertext string
}

type ciphertextInfoResult struct {
	Level     int     `json:"level"`
	Log2Scale float64 `json:"log2Scale"`
	Bytes     int     `json:"bytes"`
}

func ciphertextInfo(args ciphertextInfoArgs) (any, error) {
	if len(args.Ciphertext) > maxCiphertextB64Len {
		return nil, newCodedError(codeInvalidPayload, "ciphertext is too large")
	}

	ciphertext, err := codec.CiphertextFromB64(args.Ciphertext)
	if err != nil {
		return nil, withCode(codeInvalidPayload, err)
	}

	return ciphertextInfoResult{
		Level:     ciphertext.Level(),
		Log2Scale: ciphertext.Log2Scale(),
		Bytes:     base64.StdEncoding.DecodedLen(len(args.Ciphertext)) - padding(args.Ciphertext),
	}, nil
}

func padding(b64 string) int {
	n := 0
	for i := len(b64) - 1; i >= 0 && b64[i] == '='; i-- {
		n++
	}
	return n
}
