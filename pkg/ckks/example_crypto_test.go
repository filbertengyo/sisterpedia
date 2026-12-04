package ckks_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// Example shows the whole protocol: the client encrypts, the server computes
// on ciphertexts with only the public keys, and the client decrypts.
func Example() {
	// Client: keys and an encrypted quantity.
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	quantity, _ := client.EncryptScalar(2)

	// Server: knows only the public keys. Computes 12500 * quantity * 0.9.
	server, _ := keys.ExportPublic().NewServerCrypto()
	eval := server.NewEvaluator()
	price, _ := server.EncryptScalarForMul(12500, quantity.Level())
	subtotal, err := eval.MulFull(quantity, price)
	if err != nil {
		log.Fatal(err)
	}
	total, err := eval.MulSingle(subtotal, 0.9)
	if err != nil {
		log.Fatal(err)
	}

	// Client: decrypts the result.
	value, _ := client.DecryptScalar(total)
	fmt.Printf("%.2f (level %d)\n", value, total.Level())
	// Output: 22500.00 (level 0)
}

// ---- Ciphertext -----------------------------------------------------------

func ExampleCiphertext_Profile() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(1)
	fmt.Println(ct.Profile().Name())
	// Output: p1
}

func ExampleCiphertext_Level() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(3)
	fmt.Println(ct.Level())

	doubled, _ := client.NewEvaluator().MulSingle(ct, 2)
	fmt.Println(doubled.Level())
	// Output:
	// 2
	// 1
}

func ExampleCiphertext_Log2Scale() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(1)
	fmt.Printf("%.1f\n", ct.Log2Scale())
	// Output: 40.0
}

func ExampleCiphertext_Describe() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(1)
	fmt.Println(ct.Describe())
	// Output: ciphertext of level 2 and log2 scale 40.000000
}

func ExampleCiphertext_Validate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(1)
	fmt.Println(ct.Validate())

	var empty ckks.Ciphertext
	fmt.Println(errors.Is(empty.Validate(), ckks.ErrInvalidCiphertext))
	// Output:
	// <nil>
	// true
}

func ExampleCiphertext_HasDefaultScale() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(1)
	fmt.Println(ct.HasDefaultScale())
	// Output: true
}

func ExampleCiphertext_IsFresh() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(5)
	fmt.Println(ct.IsFresh())

	product, _ := client.NewEvaluator().MulSingle(ct, 2)
	fmt.Println(product.IsFresh())
	// Output:
	// true
	// false
}

func ExampleCiphertext_MarshalBinary() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(7.5)

	data, err := ct.MarshalBinary()
	if err != nil {
		log.Fatal(err)
	}

	var restored ckks.Ciphertext
	if err := restored.UnmarshalBinary(data); err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(restored)
	fmt.Printf("%.2f\n", value)
	// Output: 7.50
}

func ExampleCiphertext_UnmarshalBinary() {
	var ct ckks.Ciphertext
	err := ct.UnmarshalBinary([]byte("garbage"))
	fmt.Println(errors.Is(err, ckks.ErrInvalidCiphertext))
	// Output: true
}

func ExampleCiphertext_MarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(1)

	data, err := json.Marshal(ct)
	if err != nil {
		log.Fatal(err)
	}
	// Binary fields are Base64 strings; the profile is stored by name.
	var fields map[string]json.RawMessage
	_ = json.Unmarshal(data, &fields)
	fmt.Println(string(fields["profile"]), len(fields["ciphertext"]) > 2)
	// Output: "p1" true
}

func ExampleCiphertext_UnmarshalJSON() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	original, _ := client.EncryptScalar(-3.25)
	data, _ := json.Marshal(original)

	var ct ckks.Ciphertext
	if err := json.Unmarshal(data, &ct); err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(ct)
	fmt.Printf("%.2f\n", value)
	// Output: -3.25
}

// ---- ClientCrypto ---------------------------------------------------------

func ExampleClientCrypto_Keyset() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	fmt.Println(client.Keyset().Profile().Name())
	// Output: p1
}

func ExampleClientCrypto_DecryptScalar() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptScalar(12500)

	value, err := client.DecryptScalar(ct)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%.2f\n", value)
	// Output: 12500.00
}

func ExampleClientCrypto_DecryptVector() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, _ := client.EncryptVector([]float64{1, 2, 3})

	values, err := client.DecryptVector(ct, 3)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%.2f\n", values)
	// Output: [1.00 2.00 3.00]
}

// ---- ServerCrypto ---------------------------------------------------------

func ExampleServerCrypto() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()

	// The server is built from public keys only.
	server, _ := keys.ExportPublic().NewServerCrypto()
	balance, _ := server.EncryptScalar(100000)

	// Only the key owner can read it.
	client, _ := keys.NewClientCrypto()
	value, _ := client.DecryptScalar(balance)
	fmt.Printf("%.2f\n", value)
	// Output: 100000.00
}

func ExampleServerCrypto_PublicKeyset() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	fmt.Println(client.PublicKeyset().Profile().Name())
	// Output: p1
}

func ExampleServerCrypto_EncryptScalar() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, err := client.EncryptScalar(500)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ct.Level(), ct.HasDefaultScale())
	// Output: 2 true
}

func ExampleServerCrypto_EncryptVector() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	// [product_num, quantity, discount_num], as in enc_metadata.
	ct, err := client.EncryptVector([]float64{1, 2, 3})
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(ct, 3)
	fmt.Printf("%.2f\n", values)
	// Output: [1.00 2.00 3.00]
}

func ExampleServerCrypto_EncryptScalarAt() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, err := client.EncryptScalarAt(9, 1)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ct.Level())

	_, err = client.EncryptScalarAt(9, 5)
	fmt.Println(errors.Is(err, ckks.ErrInvalidArgument))
	// Output:
	// 1
	// true
}

func ExampleServerCrypto_EncryptVectorAt() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ct, err := client.EncryptVectorAt([]float64{4, 5}, 0)
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(ct, 2)
	fmt.Println(ct.Level())
	fmt.Printf("%.2f\n", values)
	// Output:
	// 0
	// [4.00 5.00]
}

func ExampleServerCrypto_EncryptScalarForMul() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	quantity, _ := client.EncryptScalar(3)

	// Encrypt the price for a product with a ciphertext at quantity's level.
	price, err := client.EncryptScalarForMul(12500, quantity.Level())
	if err != nil {
		log.Fatal(err)
	}
	subtotal, _ := eval.MulFull(quantity, price)

	// The product is back at exactly the default scale, so it can be
	// subtracted from a balance without mixing scales.
	value, _ := client.DecryptScalar(subtotal)
	fmt.Printf("%.2f %v\n", value, subtotal.HasDefaultScale())
	// Output: 37500.00 true
}

func ExampleServerCrypto_Verify() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ours, _ := client.EncryptScalar(1)
	fmt.Println(client.Verify(ours))

	p2, _ := ckks.GetProfile("p2")
	otherKeys, _ := p2.GenKeys()
	other, _ := otherKeys.NewClientCrypto()
	theirs, _ := other.EncryptScalar(1)
	fmt.Println(errors.Is(client.Verify(theirs), ckks.ErrInvalidCiphertext))
	// Output:
	// <nil>
	// true
}

func ExampleServerCrypto_NewEvaluator() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()

	a, _ := client.EncryptScalar(1)
	sum, _ := eval.AddSingle(a, 1)
	value, _ := client.DecryptScalar(sum)
	fmt.Printf("%.2f\n", value)
	// Output: 2.00
}

func ExampleServerCrypto_EncryptVectorForMul() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()

	// One quantity per slot, multiplied by one price per slot.
	quantities, _ := client.EncryptVector([]float64{2, 1, 3})
	prices, err := client.EncryptVectorForMul([]float64{12500, 15000, 9000}, quantities.Level())
	if err != nil {
		log.Fatal(err)
	}

	subtotals, _ := eval.MulFull(quantities, prices)
	values, _ := client.DecryptVector(subtotals, 3)
	fmt.Printf("%.2f %.2f %.2f %v\n", values[0], values[1], values[2], subtotals.HasDefaultScale())
	// Output: 25000.00 15000.00 27000.00 true
}
