//go:build js && wasm

package main

import (
	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/filbertengyo/sisterpedia/pkg/contract"
)

type transactionInput struct {
	ProductID  string `json:"pid"`
	Quantity   int    `json:"qty"`
	DiscountID string `json:"dsc"`
}

type encryptTransactionArgs struct {
	Ref         string
	Transaction transactionInput
}

func encryptTransaction(args encryptTransactionArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	if args.Transaction.Quantity < 0 {
		return nil, newCodedError(codeValueOutOfRange, "quantity is negative")
	}

	ciphertext, err := contract.EncryptTransactionLog(ks.crypto, contract.TransactionLog{
		ProductNumber:  args.Transaction.ProductID,
		Quantity:       args.Transaction.Quantity,
		DiscountNumber: args.Transaction.DiscountID,
	})
	if err != nil {
		return nil, err
	}

	return codec.CiphertextToB64(ciphertext)
}
