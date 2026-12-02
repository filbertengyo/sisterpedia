package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func KeysetToB64(keyset ckks.Keyset) (string, error) {
	data, err := keyset.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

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

func KeysetToJSON(keyset ckks.Keyset) (string, error) {
	raw, err := keyset.MarshalJSON()
	return string(raw), err
}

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

func PublicKeysetToB64(keyset ckks.PublicKeyset) (string, error) {
	data, err := keyset.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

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

func PublicKeysetToJSON(keyset ckks.PublicKeyset) (string, error) {
	raw, err := keyset.MarshalJSON()
	return string(raw), err
}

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
