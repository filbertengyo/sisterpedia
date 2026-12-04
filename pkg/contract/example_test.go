package contract_test

import (
	"errors"
	"fmt"
	"log"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/contract"
)

func ExampleEncryptTransactionLog() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()

	entry := contract.TransactionLog{
		Id: "01JABCDEF0123456789XYZ",
		Items: []contract.TransactionItem{
			{ProductNumber: "P001", Quantity: 2, DiscountNumber: "COMBO"},
			{ProductNumber: "P003", Quantity: 1, DiscountNumber: "NONE"},
		},
	}
	ciphertext, err := contract.EncryptTransactionLog(client, entry)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(ciphertext.IsFresh())
	// Output: true
}

func ExampleDecryptTransactionLog() {
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()
	ciphertext, _ := contract.EncryptTransactionLog(client, contract.TransactionLog{
		Id: "01JABCDEF0123456789XYZ",
		Items: []contract.TransactionItem{
			{ProductNumber: "P001", Quantity: 2, DiscountNumber: "COMBO"},
			{ProductNumber: "P003", Quantity: 1, DiscountNumber: "NONE"},
		},
	})

	entry, err := contract.DecryptTransactionLog(client, ciphertext)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", entry)

	// A ciphertext that is not a transaction log is recognized as such.
	other, _ := client.EncryptVector([]float64{1, 2, 3})
	_, err = contract.DecryptTransactionLog(client, other)
	fmt.Println(errors.Is(err, contract.ErrMagicNumberMismatch))
	fmt.Println(errors.Is(err, contract.ErrInvalidTransactionLog))
	// Output:
	// {Id:01JABCDEF0123456789XYZ Items:[{ProductNumber:P001 Quantity:2 DiscountNumber:COMBO} {ProductNumber:P003 Quantity:1 DiscountNumber:NONE}] IsNoisy:false}
	// true
	// true
}
