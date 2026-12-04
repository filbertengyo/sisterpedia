package ckks_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func ExampleGetProfile() {
	profile, err := ckks.GetProfile("p1")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.Name(), profile.Slots())

	_, err = ckks.GetProfile("p9")
	fmt.Println(err)
	fmt.Println(errors.Is(err, ckks.ErrInvalidProfile))
	// Output:
	// p1 4096
	// ckks profile "p9" not found
	// true
}

func ExampleProfiles() {
	for _, profile := range ckks.Profiles() {
		fmt.Printf("%s: logN=%d maxLevel=%d slots=%d\n",
			profile.Name(), profile.LogN(), profile.MaxLevel(), profile.Slots())
	}
	// Output:
	// p1: logN=13 maxLevel=2 slots=4096
	// p2: logN=14 maxLevel=3 slots=8192
}

func ExampleProfile_Name() {
	profile, _ := ckks.GetProfile("p2")
	fmt.Println(profile.Name())
	// Output: p2
}

func ExampleProfile_LogN() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.LogN())
	// Output: 13
}

func ExampleProfile_LogQ() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.LogQ())
	// Output: [60 40 40]
}

func ExampleProfile_LogP() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.LogP())
	// Output: [61]
}

func ExampleProfile_LogDefaultScale() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.LogDefaultScale())
	// Output: 40
}

func ExampleProfile_GaloisKeyCount() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.GaloisKeyCount())
	// Output: 4
}

func ExampleProfile_MaxLevel() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.MaxLevel())
	// Output: 2
}

func ExampleProfile_Slots() {
	profile, _ := ckks.GetProfile("p1")
	fmt.Println(profile.Slots())
	// Output: 4096
}

func ExampleProfile_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	data, err := profile.MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%q\n", data)
	// Output: "p1"
}

func ExampleProfile_UnmarshalBinary() {
	var profile ckks.Profile
	if err := profile.UnmarshalBinary([]byte("p2")); err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.Name(), profile.MaxLevel())
	// Output: p2 3
}

func ExampleProfile_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	data, err := json.Marshal(map[string]ckks.Profile{"profile": profile})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
	// Output: {"profile":"p1"}
}

func ExampleProfile_UnmarshalJSON() {
	var body struct {
		Profile ckks.Profile `json:"profile"`
	}
	if err := json.Unmarshal([]byte(`{"profile":"p2"}`), &body); err != nil {
		log.Fatal(err)
	}
	fmt.Println(body.Profile.Name())
	// Output: p2
}

func ExampleProfile_GenKeys() {
	profile, _ := ckks.GetProfile("p1")
	keys, err := profile.GenKeys()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(keys.Profile().Name(), keys.Validate())
	// Output: p1 <nil>
}

func ExampleProfile_NewPublicKeyset() {
	// The server receives the raw public key, relinearization key and
	// rotation keys (for example the fields of POST /accounts).
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	pkRaw, rlkRaw, gksRaw, _ := keys.ExportPublic().Parts()

	pks, err := profile.NewPublicKeyset(pkRaw, rlkRaw, gksRaw)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(pks.Profile().Name())

	// A secret key in place of the public key is refused.
	skRaw, _, _, _, _ := keys.Parts()
	_, err = profile.NewPublicKeyset(skRaw, rlkRaw, gksRaw)
	fmt.Println(errors.Is(err, ckks.ErrPrivateKeyMaterial))
	// Output:
	// p1
	// true
}

func ExampleProfile_NewKeyset() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	sk, pk, rlk, gks, _ := keys.Parts()

	restored, err := profile.NewKeyset(sk, pk, rlk, gks)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(restored.Validate())

	// Keys of two different key sets do not belong together.
	other, _ := profile.GenKeys()
	_, otherPK, otherRLK, otherGKs, _ := other.Parts()
	_, err = profile.NewKeyset(sk, otherPK, otherRLK, otherGKs)
	fmt.Println(errors.Is(err, ckks.ErrInvalidKeyset))
	// Output:
	// <nil>
	// true
}
