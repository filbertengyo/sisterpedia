package codec_test

import (
	"errors"
	"fmt"
	"log"
	"strings"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
)

func ExampleCiphertextToB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ciphertext, _ := client.EncryptScalar(42)

	text, err := codec.CiphertextToB64(ciphertext)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(text) > 0)
	// Output: true
}

func ExampleCiphertextFromB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ciphertext, _ := client.EncryptScalar(42)
	text, _ := codec.CiphertextToB64(ciphertext)

	decoded, err := codec.CiphertextFromB64(text)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(decoded)
	fmt.Printf("%.2f\n", value)

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.CiphertextFromB64("not base64!")
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// 42.00
	// true
}

func ExampleCiphertextToJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ciphertext, _ := client.EncryptScalar(42)

	text, err := codec.CiphertextToJSON(ciphertext)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(text, "{"))
	// Output: true
}

func ExampleCiphertextFromJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ciphertext, _ := client.EncryptScalar(42)
	text, _ := codec.CiphertextToJSON(ciphertext)

	decoded, err := codec.CiphertextFromJSON(text)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(decoded)
	fmt.Printf("%.2f\n", value)

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.CiphertextFromJSON(`{"profile":"p1"}`)
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// 42.00
	// true
}

func ExampleSecretKeyToB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	sk := keys.SK()

	text, err := codec.SecretKeyToB64(sk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(text) > 0)
	// Output: true
}

func ExampleSecretKeyFromB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	sk := keys.SK()
	text, _ := codec.SecretKeyToB64(sk)

	decoded, err := codec.SecretKeyFromB64(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.SecretKeyFromB64("not base64!")
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExampleSecretKeyToJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	sk := keys.SK()

	text, err := codec.SecretKeyToJSON(sk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(text, "{"))
	// Output: true
}

func ExampleSecretKeyFromJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	sk := keys.SK()
	text, _ := codec.SecretKeyToJSON(sk)

	decoded, err := codec.SecretKeyFromJSON(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.SecretKeyFromJSON(`{"profile":"p1"}`)
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExamplePublicKeyToB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	pk := keys.PK()

	text, err := codec.PublicKeyToB64(pk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(text) > 0)
	// Output: true
}

func ExamplePublicKeyFromB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	pk := keys.PK()
	text, _ := codec.PublicKeyToB64(pk)

	decoded, err := codec.PublicKeyFromB64(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.PublicKeyFromB64("not base64!")
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExamplePublicKeyToJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	pk := keys.PK()

	text, err := codec.PublicKeyToJSON(pk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(text, "{"))
	// Output: true
}

func ExamplePublicKeyFromJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	pk := keys.PK()
	text, _ := codec.PublicKeyToJSON(pk)

	decoded, err := codec.PublicKeyFromJSON(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.PublicKeyFromJSON(`{"profile":"p1"}`)
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExampleRelinKeyToB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	rlk := keys.RLK()

	text, err := codec.RelinKeyToB64(rlk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(text) > 0)
	// Output: true
}

func ExampleRelinKeyFromB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	rlk := keys.RLK()
	text, _ := codec.RelinKeyToB64(rlk)

	decoded, err := codec.RelinKeyFromB64(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.RelinKeyFromB64("not base64!")
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExampleRelinKeyToJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	rlk := keys.RLK()

	text, err := codec.RelinKeyToJSON(rlk)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(text, "{"))
	// Output: true
}

func ExampleRelinKeyFromJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	rlk := keys.RLK()
	text, _ := codec.RelinKeyToJSON(rlk)

	decoded, err := codec.RelinKeyFromJSON(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.RelinKeyFromJSON(`{"profile":"p1"}`)
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExampleKeysetToB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	text, err := codec.KeysetToB64(keys)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(text) > 0)
	// Output: true
}

func ExampleKeysetFromB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	text, _ := codec.KeysetToB64(keys)

	decoded, err := codec.KeysetFromB64(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.KeysetFromB64("not base64!")
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExampleKeysetToJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	text, err := codec.KeysetToJSON(keys)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(text, "{"))
	// Output: true
}

func ExampleKeysetFromJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	text, _ := codec.KeysetToJSON(keys)

	decoded, err := codec.KeysetFromJSON(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.KeysetFromJSON(`{"profile":"p1"}`)
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExamplePublicKeysetToB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	public := keys.ExportPublic()

	text, err := codec.PublicKeysetToB64(public)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(len(text) > 0)
	// Output: true
}

func ExamplePublicKeysetFromB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	public := keys.ExportPublic()
	text, _ := codec.PublicKeysetToB64(public)

	decoded, err := codec.PublicKeysetFromB64(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.PublicKeysetFromB64("not base64!")
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExamplePublicKeysetToJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	public := keys.ExportPublic()

	text, err := codec.PublicKeysetToJSON(public)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.HasPrefix(text, "{"))
	// Output: true
}

func ExamplePublicKeysetFromJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	public := keys.ExportPublic()
	text, _ := codec.PublicKeysetToJSON(public)

	decoded, err := codec.PublicKeysetFromJSON(text)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(decoded.Validate())

	// Invalid input never panics; it returns ErrInvalidPayload.
	_, err = codec.PublicKeysetFromJSON(`{"profile":"p1"}`)
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// <nil>
	// true
}

func ExampleProfileToB64() {
	profile, _ := ckks.GetProfile("p1")
	text, err := codec.ProfileToB64(profile)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)
	// Output: cDE=
}

func ExampleProfileFromB64() {
	profile, err := codec.ProfileFromB64("cDI=")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.Name())

	_, err = codec.ProfileFromB64("cDk=") // "p9"
	fmt.Println(errors.Is(err, codec.ErrInvalidPayload))
	// Output:
	// p2
	// true
}

func ExampleProfileToJSON() {
	profile, _ := ckks.GetProfile("p1")
	text, err := codec.ProfileToJSON(profile)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(text)
	// Output: "p1"
}

func ExampleProfileFromJSON() {
	profile, err := codec.ProfileFromJSON(`"p2"`)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.Name())
	// Output: p2
}

func ExampleIsPrivateKeyB64() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	sk, _ := codec.SecretKeyToB64(keys.SK())
	pk, _ := codec.PublicKeyToB64(keys.PK())

	fmt.Println(codec.IsPrivateKeyB64(sk))
	fmt.Println(codec.IsPrivateKeyB64(pk))
	fmt.Println(codec.IsPrivateKeyB64("not base64!"))
	// Output:
	// true
	// false
	// false
}
