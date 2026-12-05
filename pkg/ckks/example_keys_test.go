package ckks_test

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// ---- Keyset ---------------------------------------------------------------

func ExampleKeyset() {
	// Client side: generate keys once and keep the Keyset private.
	profile, _ := ckks.GetProfile("p1")
	keys, err := profile.GenKeys()
	if err != nil {
		log.Fatal(err)
	}

	// Send only the public part to the server.
	public := keys.ExportPublic()
	fmt.Println(public.Profile().Name())
	// Output: p1
}

func ExampleKeyset_Profile() {
	profile, _ := ckks.GetProfile("p2")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.Profile().Name())
	// Output: p2
}

func ExampleKeyset_SK() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.SK().Validate())
	// Output: <nil>
}

func ExampleKeyset_PK() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.PK().Validate())
	// Output: <nil>
}

func ExampleKeyset_RLK() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.RLK().Validate())
	// Output: <nil>
}

func ExampleKeyset_Validate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.Validate())
	// Output: <nil>
}

func ExampleKeyset_ExportPublic() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	public := keys.ExportPublic()
	fmt.Println(public.Validate())
	// Output: <nil>
}

func ExampleKeyset_ExportSecret() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	sk := keys.ExportSecret()
	fmt.Println(sk.Profile().Name(), sk.Validate())
	// Output: p1 <nil>
}

func ExampleKeyset_Parts() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	sk, pk, rlk, gks, err := keys.Parts()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(sk) > 0, len(pk) > 0, len(rlk) > 0, len(gks))
	// Output: true true true 4
}

func ExampleKeyset_NewClientCrypto() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	client, err := keys.NewClientCrypto()
	if err != nil {
		log.Fatal(err)
	}
	ct, _ := client.EncryptScalar(42)
	value, _ := client.DecryptScalar(ct)
	fmt.Printf("%.2f\n", value)
	// Output: 42.00
}

func ExampleKeyset_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := keys.MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}

	var restored ckks.Keyset
	if err := restored.UnmarshalBinary(data); err != nil {
		log.Fatal(err)
	}
	fmt.Println(restored.Validate())
	// Output: <nil>
}

func ExampleKeyset_UnmarshalBinary() {
	var keys ckks.Keyset
	err := keys.UnmarshalBinary([]byte("not a keyset"))
	fmt.Println(err != nil)
	// Output: true
}

func ExampleKeyset_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := json.Marshal(keys)
	if err != nil {
		log.Fatal(err)
	}
	// Binary fields are Base64 strings; the profile is stored by name.
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields)
	fmt.Println(string(fields["profile"]), len(fields["sk"]) > 2)
	// Output: "p1" true
}

func ExampleKeyset_UnmarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	original, _ := profile.GenKeys()
	data, _ := json.Marshal(original)

	var keys ckks.Keyset
	if err := json.Unmarshal(data, &keys); err != nil {
		log.Fatal(err)
	}
	fmt.Println(keys.Profile().Name(), keys.Validate())
	// Output: p1 <nil>
}

// ---- PublicKeyset ---------------------------------------------------------

func ExamplePublicKeyset_Profile() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.ExportPublic().Profile().Name())
	// Output: p1
}

func ExamplePublicKeyset_PK() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.ExportPublic().PK().Validate())
	// Output: <nil>
}

func ExamplePublicKeyset_RLK() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.ExportPublic().RLK().Validate())
	// Output: <nil>
}

func ExamplePublicKeyset_Validate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.ExportPublic().Validate())
	// Output: <nil>
}

func ExamplePublicKeyset_Parts() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	// pk, rlk and gks are the raw blobs sent (after Base64) in
	// POST /accounts.
	pk, rlk, gks, err := keys.ExportPublic().Parts()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(pk) > 0, len(rlk) > 0, len(gks))
	// Output: true true 4
}

func ExamplePublicKeyset_NewServerCrypto() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	server, err := keys.ExportPublic().NewServerCrypto()
	if err != nil {
		log.Fatal(err)
	}
	ct, _ := server.EncryptScalar(0)
	fmt.Println(ct.IsFresh())
	// Output: true
}

func ExamplePublicKeyset_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := keys.ExportPublic().MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}

	var restored ckks.PublicKeyset
	if err := restored.UnmarshalBinary(data); err != nil {
		log.Fatal(err)
	}
	fmt.Println(restored.Validate())
	// Output: <nil>
}

func ExamplePublicKeyset_UnmarshalBinary() {
	var pks ckks.PublicKeyset
	err := pks.UnmarshalBinary([]byte("not a keyset"))
	fmt.Println(err != nil)
	// Output: true
}

func ExamplePublicKeyset_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := json.Marshal(keys.ExportPublic())
	if err != nil {
		log.Fatal(err)
	}
	// Binary fields are Base64 strings; the profile is stored by name.
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields)
	fmt.Println(string(fields["profile"]), len(fields["pk"]) > 2)
	// Output: "p1" true
}

func ExamplePublicKeyset_UnmarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := json.Marshal(keys.ExportPublic())

	var pks ckks.PublicKeyset
	if err := json.Unmarshal(data, &pks); err != nil {
		log.Fatal(err)
	}
	fmt.Println(pks.Profile().Name(), pks.Validate())
	// Output: p1 <nil>
}

// ---- SecretKey ------------------------------------------------------------

func ExampleSecretKey_Profile() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.SK().Profile().Name())
	// Output: p1
}

func ExampleSecretKey_Validate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.SK().Validate())
	// Output: <nil>
}

func ExampleSecretKey_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := keys.SK().MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ckks.LooksLikePrivateKey(data))
	// Output: true
}

func ExampleSecretKey_UnmarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := keys.SK().MarshalBinary()

	var sk ckks.SecretKey
	if err := sk.UnmarshalBinary(data); err != nil {
		log.Fatal(err)
	}
	fmt.Println(sk.Profile().Name(), sk.Validate())
	// Output: p1 <nil>
}

func ExampleSecretKey_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := json.Marshal(keys.SK())
	if err != nil {
		log.Fatal(err)
	}
	// Binary fields are Base64 strings; the profile is stored by name.
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields)
	fmt.Println(string(fields["profile"]), len(fields["secretKey"]) > 2)
	// Output: "p1" true
}

func ExampleSecretKey_UnmarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := json.Marshal(keys.SK())

	var sk ckks.SecretKey
	if err := json.Unmarshal(data, &sk); err != nil {
		log.Fatal(err)
	}
	fmt.Println(sk.Validate())
	// Output: <nil>
}

// ---- PublicKey ------------------------------------------------------------

func ExamplePublicKey_Profile() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.PK().Profile().Name())
	// Output: p1
}

func ExamplePublicKey_Validate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.PK().Validate())
	// Output: <nil>
}

func ExamplePublicKey_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := keys.PK().MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ckks.LooksLikePrivateKey(data))
	// Output: false
}

func ExamplePublicKey_UnmarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := keys.PK().MarshalBinary()

	var pk ckks.PublicKey
	if err := pk.UnmarshalBinary(data); err != nil {
		log.Fatal(err)
	}
	fmt.Println(pk.Profile().Name(), pk.Validate())
	// Output: p1 <nil>
}

func ExamplePublicKey_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := json.Marshal(keys.PK())
	if err != nil {
		log.Fatal(err)
	}
	// Binary fields are Base64 strings; the profile is stored by name.
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields)
	fmt.Println(string(fields["profile"]), len(fields["publicKey"]) > 2)
	// Output: "p1" true
}

func ExamplePublicKey_UnmarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := json.Marshal(keys.PK())

	var pk ckks.PublicKey
	if err := json.Unmarshal(data, &pk); err != nil {
		log.Fatal(err)
	}
	fmt.Println(pk.Validate())
	// Output: <nil>
}

// ---- RelinKey -------------------------------------------------------------

func ExampleRelinKey_Profile() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.RLK().Profile().Name())
	// Output: p1
}

func ExampleRelinKey_Validate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	fmt.Println(keys.RLK().Validate())
	// Output: <nil>
}

func ExampleRelinKey_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := keys.RLK().MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(data) > 0)
	// Output: true
}

func ExampleRelinKey_UnmarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := keys.RLK().MarshalBinary()

	var rlk ckks.RelinKey
	if err := rlk.UnmarshalBinary(data); err != nil {
		log.Fatal(err)
	}
	fmt.Println(rlk.Profile().Name(), rlk.Validate())
	// Output: p1 <nil>
}

func ExampleRelinKey_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	data, err := json.Marshal(keys.RLK())
	if err != nil {
		log.Fatal(err)
	}
	// Binary fields are Base64 strings; the profile is stored by name.
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields)
	fmt.Println(string(fields["Profile"]), len(fields["RelinKey"]) > 2)
	// Output: "p1" true
}

func ExampleRelinKey_UnmarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	data, _ := json.Marshal(keys.RLK())

	var rlk ckks.RelinKey
	if err := json.Unmarshal(data, &rlk); err != nil {
		log.Fatal(err)
	}
	fmt.Println(rlk.Validate())
	// Output: <nil>
}

// ---- LooksLikePrivateKey --------------------------------------------------

func ExampleLooksLikePrivateKey() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	skRaw, pkRaw, _, _, _ := keys.Parts()

	fmt.Println(ckks.LooksLikePrivateKey(skRaw))
	fmt.Println(ckks.LooksLikePrivateKey(pkRaw))
	fmt.Println(ckks.LooksLikePrivateKey([]byte("hello")))
	// Output:
	// true
	// false
	// false
}
