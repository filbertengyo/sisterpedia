//go:build js && wasm

package main

import (
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/filbertengyo/sisterpedia/pkg/contract"
)

type transactionItemInput struct {
	ProductID  string `json:"pid"`
	Quantity   int    `json:"qty"`
	DiscountID string `json:"dsc"`
}

// transactionInput is one order: {items: [{pid, qty, dsc}, ...]}.
type transactionInput struct {
	Items []transactionItemInput `json:"items"`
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

	if len(args.Transaction.Items) == 0 {
		return nil, newCodedError(codeInvalidPayload, "transaction has no items")
	}

	items := make([]contract.TransactionItem, len(args.Transaction.Items))
	for i, item := range args.Transaction.Items {
		if item.Quantity < 0 {
			return nil, newCodedError(codeValueOutOfRange, fmt.Sprintf("item %d: quantity is negative", i))
		}

		items[i] = contract.TransactionItem{
			ProductNumber:  item.ProductID,
			Quantity:       item.Quantity,
			DiscountNumber: item.DiscountID,
		}
	}

	ciphertext, err := contract.EncryptTransactionLog(ks.crypto, contract.TransactionLog{Items: items})
	if err != nil {
		return nil, err
	}

	return codec.CiphertextToB64(ciphertext)
}
