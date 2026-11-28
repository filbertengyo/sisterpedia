package codec

import (
	"encoding/base64"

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

func CiphertextFromB64(b64 string) (ckks.Ciphertext, error) {
	var ciphertext ckks.Ciphertext
	var err error

	defer func() {
		if r := recover(); r != nil {
			ciphertext = ckks.Ciphertext{}
			err = new(ErrInvalidPayload)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.Ciphertext{}, err
	}

	err = ciphertext.UnmarshalBinary(data)
	if err != nil {
		return ckks.Ciphertext{}, err
	}

	err = ciphertext.Validate()
	if err != nil {
		return ckks.Ciphertext{}, err
	}

	return ciphertext, nil
}

func CiphertextToJSON(ciphertext ckks.Ciphertext) (string, error) {
	raw, err := ciphertext.MarshalJSON()
	return string(raw), err
}

func CiphertextFromJSON(json string) (ckks.Ciphertext, error) {
	var ciphertext ckks.Ciphertext
	var err error

	defer func() {
		if r := recover(); r != nil {
			ciphertext = ckks.Ciphertext{}
			err = new(ErrInvalidPayload)
		}
	}()

	err = ciphertext.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.Ciphertext{}, err
	}

	err = ciphertext.Validate()
	if err != nil {
		return ckks.Ciphertext{}, err
	}

	return ciphertext, nil
}
