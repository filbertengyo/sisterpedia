package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func CiphertextToB64(ciphertext ckks.Ciphertext) (string, error) {
	data, err := ciphertext.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

func CiphertextFromB64(b64 string) (ciphertext ckks.Ciphertext, err error) {
	defer func() {
		if r := recover(); r != nil {
			ciphertext = ckks.Ciphertext{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.Ciphertext{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = ciphertext.UnmarshalBinary(data)
	if err != nil {
		return ckks.Ciphertext{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = ciphertext.Validate()
	if err != nil {
		return ckks.Ciphertext{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return ciphertext, nil
}

func CiphertextToJSON(ciphertext ckks.Ciphertext) (string, error) {
	raw, err := ciphertext.MarshalJSON()
	return string(raw), err
}

func CiphertextFromJSON(json string) (ciphertext ckks.Ciphertext, err error) {
	defer func() {
		if r := recover(); r != nil {
			ciphertext = ckks.Ciphertext{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = ciphertext.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.Ciphertext{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = ciphertext.Validate()
	if err != nil {
		return ckks.Ciphertext{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return ciphertext, nil
}

// IsPrivateKeyB64 reports whether b64 decodes to a serialized private (secret) key.
// Servers use it to reject a payload that carries one in a public field.
func IsPrivateKeyB64(b64 string) bool {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return false
	}

	return ckks.LooksLikePrivateKey(data)
}
