package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func SecretKeyToB64(secretKey ckks.SecretKey) (string, error) {
	data, err := secretKey.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

func SecretKeyFromB64(b64 string) (secretKey ckks.SecretKey, err error) {
	defer func() {
		if r := recover(); r != nil {
			secretKey = ckks.SecretKey{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.SecretKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = secretKey.UnmarshalBinary(data)
	if err != nil {
		return ckks.SecretKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = secretKey.Validate()
	if err != nil {
		return ckks.SecretKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return secretKey, nil
}

func SecretKeyToJSON(secretKey ckks.SecretKey) (string, error) {
	raw, err := secretKey.MarshalJSON()
	return string(raw), err
}

func SecretKeyFromJSON(json string) (secretKey ckks.SecretKey, err error) {
	defer func() {
		if r := recover(); r != nil {
			secretKey = ckks.SecretKey{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = secretKey.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.SecretKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = secretKey.Validate()
	if err != nil {
		return ckks.SecretKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return secretKey, nil
}

func PublicKeyToB64(publicKey ckks.PublicKey) (string, error) {
	data, err := publicKey.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

func PublicKeyFromB64(b64 string) (publicKey ckks.PublicKey, err error) {
	defer func() {
		if r := recover(); r != nil {
			publicKey = ckks.PublicKey{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.PublicKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = publicKey.UnmarshalBinary(data)
	if err != nil {
		return ckks.PublicKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = publicKey.Validate()
	if err != nil {
		return ckks.PublicKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return publicKey, nil
}

func PublicKeyToJSON(publicKey ckks.PublicKey) (string, error) {
	raw, err := publicKey.MarshalJSON()
	return string(raw), err
}

func PublicKeyFromJSON(json string) (publicKey ckks.PublicKey, err error) {
	defer func() {
		if r := recover(); r != nil {
			publicKey = ckks.PublicKey{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = publicKey.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.PublicKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = publicKey.Validate()
	if err != nil {
		return ckks.PublicKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return publicKey, nil
}

func RelinKeyToB64(relinKey ckks.RelinKey) (string, error) {
	data, err := relinKey.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

func RelinKeyFromB64(b64 string) (relinKey ckks.RelinKey, err error) {
	defer func() {
		if r := recover(); r != nil {
			relinKey = ckks.RelinKey{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.RelinKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = relinKey.UnmarshalBinary(data)
	if err != nil {
		return ckks.RelinKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = relinKey.Validate()
	if err != nil {
		return ckks.RelinKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return relinKey, nil
}

func RelinKeyToJSON(relinKey ckks.RelinKey) (string, error) {
	raw, err := relinKey.MarshalJSON()
	return string(raw), err
}

func RelinKeyFromJSON(json string) (relinKey ckks.RelinKey, err error) {
	defer func() {
		if r := recover(); r != nil {
			relinKey = ckks.RelinKey{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = relinKey.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.RelinKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = relinKey.Validate()
	if err != nil {
		return ckks.RelinKey{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return relinKey, nil
}
