package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// KeysetToB64 encodes a full keyset (secret key included) as standard Base64 (RFC 4648, padded) of
// ckks.Keyset.MarshalBinary. Decode it with KeysetFromB64. Errors are those of
// MarshalBinary.
func KeysetToB64(keyset ckks.Keyset) (string, error) {
	data, err := keyset.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

// KeysetFromB64 decodes the output of KeysetToB64. The result is unmarshaled and checked with Validate.
// Any failure, including invalid Base64 or a panic inside the library,
// returns an error wrapping ErrInvalidPayload.
func KeysetFromB64(b64 string) (keyset ckks.Keyset, err error) {
	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.Keyset{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.Keyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = keyset.UnmarshalBinary(data)
	if err != nil {
		return ckks.Keyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.Keyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return keyset, nil
}

// KeysetToJSON encodes a full keyset (secret key included) as the JSON text of ckks.Keyset.MarshalJSON.
// Decode it with KeysetFromJSON.
func KeysetToJSON(keyset ckks.Keyset) (string, error) {
	raw, err := keyset.MarshalJSON()
	return string(raw), err
}

// KeysetFromJSON decodes the output of KeysetToJSON. The result is unmarshaled and checked with Validate.
// Any failure returns an error wrapping ErrInvalidPayload.
func KeysetFromJSON(json string) (keyset ckks.Keyset, err error) {
	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.Keyset{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = keyset.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.Keyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.Keyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return keyset, nil
}

// PublicKeysetToB64 encodes a public keyset as standard Base64 (RFC 4648, padded) of
// ckks.PublicKeyset.MarshalBinary. Decode it with PublicKeysetFromB64. Errors are those of
// MarshalBinary.
func PublicKeysetToB64(keyset ckks.PublicKeyset) (string, error) {
	data, err := keyset.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

// PublicKeysetFromB64 decodes the output of PublicKeysetToB64. The result is unmarshaled and checked with Validate.
// Any failure, including invalid Base64 or a panic inside the library,
// returns an error wrapping ErrInvalidPayload.
func PublicKeysetFromB64(b64 string) (keyset ckks.PublicKeyset, err error) {
	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.PublicKeyset{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.PublicKeyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = keyset.UnmarshalBinary(data)
	if err != nil {
		return ckks.PublicKeyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.PublicKeyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return keyset, nil
}

// PublicKeysetToJSON encodes a public keyset as the JSON text of ckks.PublicKeyset.MarshalJSON.
// Decode it with PublicKeysetFromJSON.
func PublicKeysetToJSON(keyset ckks.PublicKeyset) (string, error) {
	raw, err := keyset.MarshalJSON()
	return string(raw), err
}

// PublicKeysetFromJSON decodes the output of PublicKeysetToJSON. The result is unmarshaled and checked with Validate.
// Any failure returns an error wrapping ErrInvalidPayload.
func PublicKeysetFromJSON(json string) (keyset ckks.PublicKeyset, err error) {
	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.PublicKeyset{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = keyset.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.PublicKeyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.PublicKeyset{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return keyset, nil
}
