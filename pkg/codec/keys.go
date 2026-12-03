package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// SecretKeyToB64 encodes a secret key as standard Base64 (RFC 4648, padded) of
// ckks.SecretKey.MarshalBinary. Decode it with SecretKeyFromB64. Errors are those of
// MarshalBinary.
func SecretKeyToB64(secretKey ckks.SecretKey) (string, error) {
	data, err := secretKey.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

// SecretKeyFromB64 decodes the output of SecretKeyToB64. The result is unmarshaled and checked with Validate.
// Any failure, including invalid Base64 or a panic inside the library,
// returns an error wrapping ErrInvalidPayload.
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

// SecretKeyToJSON encodes a secret key as the JSON text of ckks.SecretKey.MarshalJSON.
// Decode it with SecretKeyFromJSON.
func SecretKeyToJSON(secretKey ckks.SecretKey) (string, error) {
	raw, err := secretKey.MarshalJSON()
	return string(raw), err
}

// SecretKeyFromJSON decodes the output of SecretKeyToJSON. The result is unmarshaled and checked with Validate.
// Any failure returns an error wrapping ErrInvalidPayload.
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

// PublicKeyToB64 encodes a public key as standard Base64 (RFC 4648, padded) of
// ckks.PublicKey.MarshalBinary. Decode it with PublicKeyFromB64. Errors are those of
// MarshalBinary.
func PublicKeyToB64(publicKey ckks.PublicKey) (string, error) {
	data, err := publicKey.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

// PublicKeyFromB64 decodes the output of PublicKeyToB64. The result is unmarshaled and checked with Validate.
// Any failure, including invalid Base64 or a panic inside the library,
// returns an error wrapping ErrInvalidPayload.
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

// PublicKeyToJSON encodes a public key as the JSON text of ckks.PublicKey.MarshalJSON.
// Decode it with PublicKeyFromJSON.
func PublicKeyToJSON(publicKey ckks.PublicKey) (string, error) {
	raw, err := publicKey.MarshalJSON()
	return string(raw), err
}

// PublicKeyFromJSON decodes the output of PublicKeyToJSON. The result is unmarshaled and checked with Validate.
// Any failure returns an error wrapping ErrInvalidPayload.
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

// RelinKeyToB64 encodes a relinearization key as standard Base64 (RFC 4648, padded) of
// ckks.RelinKey.MarshalBinary. Decode it with RelinKeyFromB64. Errors are those of
// MarshalBinary.
func RelinKeyToB64(relinKey ckks.RelinKey) (string, error) {
	data, err := relinKey.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

// RelinKeyFromB64 decodes the output of RelinKeyToB64. The result is unmarshaled and checked with Validate.
// Any failure, including invalid Base64 or a panic inside the library,
// returns an error wrapping ErrInvalidPayload.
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

// RelinKeyToJSON encodes a relinearization key as the JSON text of ckks.RelinKey.MarshalJSON.
// Decode it with RelinKeyFromJSON.
func RelinKeyToJSON(relinKey ckks.RelinKey) (string, error) {
	raw, err := relinKey.MarshalJSON()
	return string(raw), err
}

// RelinKeyFromJSON decodes the output of RelinKeyToJSON. The result is unmarshaled and checked with Validate.
// Any failure returns an error wrapping ErrInvalidPayload.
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
