package codec

import (
	"encoding/base64"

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

func KeysetFromB64(b64 string) (ckks.Keyset, error) {
	var keyset ckks.Keyset
	var err error

	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.Keyset{}
			err = new(ErrInvalidPayload)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.Keyset{}, err
	}

	err = keyset.UnmarshalBinary(data)
	if err != nil {
		return ckks.Keyset{}, err
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.Keyset{}, err
	}

	return keyset, nil
}

func KeysetToJSON(keyset ckks.Keyset) (string, error) {
	raw, err := keyset.MarshalJSON()
	return string(raw), err
}

func KeysetFromJSON(json string) (ckks.Keyset, error) {
	var keyset ckks.Keyset
	var err error

	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.Keyset{}
			err = new(ErrInvalidPayload)
		}
	}()

	err = keyset.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.Keyset{}, err
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.Keyset{}, err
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

func PublicKeysetFromB64(b64 string) (ckks.PublicKeyset, error) {
	var keyset ckks.PublicKeyset
	var err error

	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.PublicKeyset{}
			err = new(ErrInvalidPayload)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.PublicKeyset{}, err
	}

	err = keyset.UnmarshalBinary(data)
	if err != nil {
		return ckks.PublicKeyset{}, err
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.PublicKeyset{}, err
	}

	return keyset, nil
}

func PublicKeysetToJSON(keyset ckks.PublicKeyset) (string, error) {
	raw, err := keyset.MarshalJSON()
	return string(raw), err
}

func PublicKeysetFromJSON(json string) (ckks.PublicKeyset, error) {
	var keyset ckks.PublicKeyset
	var err error

	defer func() {
		if r := recover(); r != nil {
			keyset = ckks.PublicKeyset{}
			err = new(ErrInvalidPayload)
		}
	}()

	err = keyset.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.PublicKeyset{}, err
	}

	err = keyset.Validate()
	if err != nil {
		return ckks.PublicKeyset{}, err
	}

	return keyset, nil
}
