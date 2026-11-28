package codec

import (
	"testing"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func TestProfileB64Marshal(t *testing.T) {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		t.Errorf("error when retrieving profile: %v", err)
		return
	}

	payload, err := ProfileToB64(profile)
	if err != nil {
		t.Errorf("error encoding profile: %v", err)
		return
	}

	reformedProfile, err := ProfileFromB64(payload)
	if err != nil {
		t.Errorf("error decoding profile: %v", err)
		return
	}

	reformedPayload, err := ProfileToB64(reformedProfile)
	if err != nil {
		t.Errorf("error reencoding profile: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded profile does not match original")
		return
	}
}

func TestProfileJSONMarshal(t *testing.T) {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		t.Errorf("error when retrieving profile: %v", err)
		return
	}

	payload, err := ProfileToJSON(profile)
	if err != nil {
		t.Errorf("error encoding profile: %v", err)
		return
	}

	reformedProfile, err := ProfileFromJSON(payload)
	if err != nil {
		t.Errorf("error decoding profile: %v", err)
		return
	}

	reformedPayload, err := ProfileToJSON(reformedProfile)
	if err != nil {
		t.Errorf("error reencoding profile: %v", err)
		return
	}

	if payload != reformedPayload {
		t.Error("reencoded profile does not match original")
		return
	}
}
