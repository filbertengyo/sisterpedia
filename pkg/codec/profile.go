package codec

import (
	"encoding/base64"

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

func ProfileFromB64(b64 string) (ckks.Profile, error) {
	data, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		return ckks.Profile{}, err
	}

	var profile ckks.Profile
	err = profile.UnmarshalBinary(data)
	if err != nil {
		return ckks.Profile{}, err
	}

	return profile, nil
}

func ProfileToJSON(profile ckks.Profile) (string, error) {
	raw, err := profile.MarshalJSON()
	return string(raw), err
}

func ProfileFromJSON(json string) (ckks.Profile, error) {
	var profile ckks.Profile
	err := profile.UnmarshalJSON([]byte(json))
	if err != nil {
		return ckks.Profile{}, err
	}

	return profile, nil
}
