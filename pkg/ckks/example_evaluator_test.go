package ckks_test

import (
	"errors"
	"fmt"
	"log"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

func ExampleEvaluator_ServerCrypto() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	fmt.Println(eval.ServerCrypto().PublicKeyset().Profile().Name())
	// Output: p1
}

func ExampleEvaluator_AddFull() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	balance, _ := client.EncryptScalar(10000)
	topup, _ := client.EncryptScalar(2500)

	sum, err := eval.AddFull(balance, topup)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(sum)
	fmt.Printf("%.2f\n", value)
	// Output: 12500.00
}

func ExampleEvaluator_AddPartial() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	ct, _ := client.EncryptVector([]float64{1, 2, 3})

	sum, err := eval.AddPartial(ct, []float64{10, 20, 30})
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(sum, 3)
	fmt.Printf("%.2f\n", values)
	// Output: [11.00 22.00 33.00]
}

func ExampleEvaluator_AddSingle() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	ct, _ := client.EncryptVector([]float64{1, 2})

	// Only slot 0 changes.
	sum, err := eval.AddSingle(ct, 100)
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(sum, 2)
	fmt.Printf("%.2f\n", values)
	// Output: [101.00 2.00]
}

func ExampleEvaluator_SubFull() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	balance, _ := client.EncryptScalar(50000)
	bill, _ := client.EncryptScalar(22500)

	remaining, err := eval.SubFull(balance, bill)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(remaining)
	fmt.Printf("%.2f\n", value)
	// Output: 27500.00
}

func ExampleEvaluator_SubPartial() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	ct, _ := client.EncryptVector([]float64{10, 20, 30})

	diff, err := eval.SubPartial(ct, []float64{1, 2, 3})
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(diff, 3)
	fmt.Printf("%.2f\n", values)
	// Output: [9.00 18.00 27.00]
}

func ExampleEvaluator_SubSingle() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	subtotal, _ := client.EncryptScalar(22500)

	// Apply a fixed 500 discount.
	total, err := eval.SubSingle(subtotal, 500)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(total)
	fmt.Printf("%.2f\n", value)
	// Output: 22000.00
}

func ExampleEvaluator_MulFull() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	a, _ := client.EncryptScalar(6)
	b, _ := client.EncryptScalar(7)

	product, err := eval.MulFull(a, b)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(product)
	fmt.Printf("%.2f (level %d)\n", value, product.Level())

	// p1 allows two multiplications; a third one has no level left.
	product, _ = eval.MulFull(product, b)
	_, err = eval.MulFull(product, b)
	fmt.Println(errors.Is(err, ckks.ErrExhausted))
	// Output:
	// 42.00 (level 1)
	// true
}

func ExampleEvaluator_MulPartial() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	quantities, _ := client.EncryptVector([]float64{1, 2, 3})

	// Multiply each slot by its own price.
	totals, err := eval.MulPartial(quantities, []float64{12500, 15000, 9000})
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(totals, 3)
	fmt.Printf("%.2f\n", values)
	// Output: [12500.00 30000.00 27000.00]
}

func ExampleEvaluator_MulSingle() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	subtotal, _ := client.EncryptScalar(25000)

	// Apply a 10% discount.
	total, err := eval.MulSingle(subtotal, 0.9)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(total)
	fmt.Printf("%.2f\n", value)
	// Output: 22500.00
}

func ExampleEvaluator_Rotate() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	ct, _ := client.EncryptVector([]float64{10, 20, 30, 40})

	rotated, err := eval.Rotate(ct, 1)
	if err != nil {
		log.Fatal(err)
	}
	values, _ := client.DecryptVector(rotated, 3)
	fmt.Printf("%.2f %.2f %.2f\n", values[0], values[1], values[2])

	// Rotations beyond the rotation keys are refused.
	_, err = eval.Rotate(ct, 1<<profile.GaloisKeyCount())
	fmt.Println(errors.Is(err, ckks.ErrInvalidArgument))
	// Output:
	// 20.00 30.00 40.00
	// true
}

func ExampleEvaluator_InnerSum() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	eval := client.NewEvaluator()
	subtotals, _ := client.EncryptVector([]float64{25000, 15000, 27000})

	// n must be a power of two: 4 covers the three subtotals.
	total, err := eval.InnerSum(subtotals, 4)
	if err != nil {
		log.Fatal(err)
	}
	value, _ := client.DecryptScalar(total)
	fmt.Printf("%.2f\n", value)
	// Output: 67000.00
}
