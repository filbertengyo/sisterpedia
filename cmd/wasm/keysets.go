//go:build js && wasm

package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
)

const (
	maxCiphertextB64Len = 4 << 20
	maxKeysetJSONLen    = 48 << 20
)

type loadedKeyset struct {
	keyset ckks.Keyset
	crypto ckks.ClientCrypto
}

var keysets = map[string]*loadedKeyset{}

func storeKeyset(keyset ckks.Keyset) (string, error) {
	crypto, err := keyset.NewClientCrypto()
	if err != nil {
		return "", err
	}

	var id [16]byte
	_, err = rand.Read(id[:])
	if err != nil {
		return "", fmt.Errorf("could not generate keyset ref: %w", err)
	}

	ref := hex.EncodeToString(id[:])
	keysets[ref] = &loadedKeyset{keyset: keyset, crypto: crypto}

	return ref, nil
}

func lookupKeyset(ref string) (*loadedKeyset, error) {
	ks, ok := keysets[ref]
	if !ok {
		return nil, newCodedError(codeInvalidPayload, "unknown keyset ref")
	}
	return ks, nil
}

func parseCiphertext(b64 string, profile ckks.Profile) (ckks.Ciphertext, error) {
	if len(b64) > maxCiphertextB64Len {
		return ckks.Ciphertext{}, newCodedError(codeInvalidPayload, "ciphertext is too large")
	}

	ciphertext, err := codec.CiphertextFromB64(b64)
	if err != nil {
		return ckks.Ciphertext{}, withCode(codeInvalidPayload, err)
	}

	if ciphertext.Profile().Name() != profile.Name() {
		return ckks.Ciphertext{}, newCodedError(codeParamsMismatch, "ciphertext profile does not match keyset profile")
	}

	return ciphertext, nil
}

func parseKeyset(raw json.RawMessage) (ckks.Keyset, error) {
	if len(raw) > maxKeysetJSONLen {
		return ckks.Keyset{}, newCodedError(codeInvalidPayload, "keyset is too large")
	}

	var header struct {
		Profile string `json:"profile"`
	}
	err := json.Unmarshal(raw, &header)
	if err != nil {
		return ckks.Keyset{}, newCodedError(codeInvalidPayload, "keyset is not an object")
	}

	_, err = ckks.GetProfile(header.Profile)
	if err != nil {
		return ckks.Keyset{}, withCode(codeUnknownProfile, err)
	}

	keyset, err := decodeKeyset(raw)
	if err != nil {
		return ckks.Keyset{}, withCode(codeInvalidPayload, err)
	}

	err = validateKeysComponents(keyset)
	if err != nil {
		return ckks.Keyset{}, withCode(codeInvalidPayload, err)
	}

	err = safeValidate(keyset.Validate)
	if err != nil {
		return ckks.Keyset{}, withCode(codeKeysMismatch, err)
	}

	return keyset, nil
}

func decodeKeyset(raw json.RawMessage) (keyset ckks.Keyset, err error) {
	defer recoverPanic(&err)

	err = keyset.UnmarshalJSON(raw)
	return keyset, err
}

func validateKeysComponents(keyset ckks.Keyset) error {
	validators := []func() error{
		keyset.SK().Validate,
		keyset.PK().Validate,
		keyset.RLK().Validate,
	}
	for _, gk := range keyset.GaloisKeys() {
		validators = append(validators, gk.Validate)
	}

	for _, validate := range validators {
		err := safeValidate(validate)
		if err != nil {
			return err
		}
	}
	return nil
}

func safeValidate(validate func() error) (err error) {
	defer recoverPanic(&err)
	return validate()
}

func recoverPanic(err *error) {
	if r := recover(); r != nil {
		*err = fmt.Errorf("%w: %v", codec.ErrInvalidPayload, r)
	}
}
