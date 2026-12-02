package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func ProfileToB64(profile ckks.Profile) (string, error) {
	data, err := profile.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

func ProfileFromB64(b64 string) (profile ckks.Profile, err error) {
	defer func() {
		if r := recover(); r != nil {
			profile = ckks.Profile{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.Profile{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	err = profile.UnmarshalBinary(data)
	if err != nil {
		return ckks.Profile{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return profile, nil
}

func ProfileToJSON(profile ckks.Profile) (string, error) {
	raw, err := profile.MarshalJSON()
	return string(raw), err
}

func ProfileFromJSON(json string) (profile ckks.Profile, err error) {
	defer func() {
		if r := recover(); r != nil {
			profile = ckks.Profile{}
			err = fmt.Errorf("%w: %v", ErrInvalidPayload, r)
		}
	}()

	err = profile.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.Profile{}, fmt.Errorf("%w: %w", ErrInvalidPayload, err)
	}

	return profile, nil
}
