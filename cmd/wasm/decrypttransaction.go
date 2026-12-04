//go:build js && wasm

package main

import (
	"github.com/filbertengyo/sisterpedia/pkg/contract"
)

const warningMetadataUncertain = "metadata_uncertain"

type decryptTransactionArgs struct {
	Ref        string
	Ciphertext string
}

type transactionItemOutput struct {
	ProductID  string `json:"productId"`
	Quantity   int    `json:"quantity"`
	DiscountID string `json:"discountId"`
}

// transactionOutput is one decrypted order: {items: [...], warning}.
type transactionOutput struct {
	Items   []transactionItemOutput `json:"items"`
	Warning *string                 `json:"warning"`
}

func decryptTransaction(args decryptTransactionArgs) (any, error) {
	ks, err := lookupKeyset(args.Ref)
	if err != nil {
		return nil, err
	}

	ciphertext, err := parseCiphertext(args.Ciphertext, ks.keyset.Profile())
	if err != nil {
		return nil, err
	}

	log, err := contract.DecryptTransactionLog(ks.crypto, ciphertext)
	if err != nil {
		return nil, withCode(codeInvalidPayload, err)
	}

	var warning *string
	if log.IsNoisy {
		w := warningMetadataUncertain
		warning = &w
	}

	items := make([]transactionItemOutput, len(log.Items))
	for i, item := range log.Items {
		items[i] = transactionItemOutput{
			ProductID:  item.ProductNumber,
			Quantity:   item.Quantity,
			DiscountID: item.DiscountNumber,
		}
	}

	return transactionOutput{Items: items, Warning: warning}, nil
}
