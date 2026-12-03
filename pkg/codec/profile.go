package codec

import (
	"encoding/base64"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// ProfileToB64 encodes a profile as standard Base64 (RFC 4648, padded) of
// ckks.Profile.MarshalBinary. Decode it with ProfileFromB64. Errors are those of
// MarshalBinary.
func ProfileToB64(profile ckks.Profile) (string, error) {
	data, err := profile.MarshalBinary()
	if err != nil {
		return "", err
	}

	b64 := base64.StdEncoding.EncodeToString(data)
	return b64, nil
}

// ProfileFromB64 decodes the output of ProfileToB64. The result is unmarshaled.
// Any failure, including invalid Base64 or a panic inside the library,
// returns an error wrapping ErrInvalidPayload.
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

// ProfileToJSON encodes a profile as the JSON text of ckks.Profile.MarshalJSON.
// Decode it with ProfileFromJSON.
func ProfileToJSON(profile ckks.Profile) (string, error) {
	raw, err := profile.MarshalJSON()
	return string(raw), err
}

// ProfileFromJSON decodes the output of ProfileToJSON. The result is unmarshaled.
// Any failure returns an error wrapping ErrInvalidPayload.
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
