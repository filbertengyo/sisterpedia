---
title: Quickstart
description: Activate an account, top up, buy one product and a cart, and read the history from Go.
---

This program runs the whole protocol against a local server using the public
Go packages. Everything sensitive is encrypted on the client; the server only
ever sees ciphertexts.

## 1. Start the server

```sh
make run-server        # listens on :8000, stores data in server_data/
```

## 2. Run the client

Save the program below inside the repository (for example as
`cmd/quickstart/main.go`) and run it with `go run ./cmd/quickstart`.

```go title="cmd/quickstart/main.go"
package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/filbertengyo/sisterpedia/pkg/contract"
)

const server = "http://localhost:8000"

// call sends body (if any) as JSON and decodes the JSON response into out.
func call(method, path string, body, out any) {
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			log.Fatal(err)
		}
	}
	req, _ := http.NewRequest(method, server+path, &buf)
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		log.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		var e struct{ Error, Detail string }
		_ = json.NewDecoder(resp.Body).Decode(&e)
		log.Fatalf("%s %s: %d %s: %s", method, path, resp.StatusCode, e.Error, e.Detail)
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		log.Fatal(err)
	}
}

// enc encrypts values and returns the Base64 form used by enc_* fields.
func enc(client ckks.ClientCrypto, values ...float64) string {
	ct, err := client.EncryptVector(values)
	if err != nil {
		log.Fatal(err)
	}
	b64, err := codec.CiphertextToB64(ct)
	if err != nil {
		log.Fatal(err)
	}
	return b64
}

// dec decrypts the first n slots of an enc_* field.
func dec(client ckks.ClientCrypto, b64 string, n int) []float64 {
	ct, err := codec.CiphertextFromB64(b64)
	if err != nil {
		log.Fatal(err)
	}
	values, err := client.DecryptVector(ct, n)
	if err != nil {
		log.Fatal(err)
	}
	return values
}

func main() {
	// 1. Generate keys. The Keyset (secret key included) stays here.
	profile, _ := ckks.GetProfile("p1")
	keys, _ := profile.GenKeys()
	client, _ := keys.NewClientCrypto()

	// 2. Activate the account with the public keys and Enc(0).
	pk, rlk, gks, _ := keys.ExportPublic().Parts()
	galoisKeys := make([]string, len(gks))
	for i, gk := range gks {
		galoisKeys[i] = base64.StdEncoding.EncodeToString(gk)
	}
	var activated struct{ Status string }
	call("POST", "/accounts", map[string]any{
		"user_id":     "vanessa",
		"profile":     profile.Name(),
		"public_key":  base64.StdEncoding.EncodeToString(pk),
		"relin_key":   base64.StdEncoding.EncodeToString(rlk),
		"galois_keys": galoisKeys,
		"enc_balance": enc(client, 0),
	}, &activated)
	fmt.Println("activate:", activated.Status)

	// 3. Top up 50 000.
	var balance struct {
		EncBalance string `json:"enc_balance"`
	}
	call("POST", "/accounts/vanessa/topup", map[string]string{"enc_amount": enc(client, 50000)}, &balance)
	fmt.Printf("balance after top-up: %.2f\n", dec(client, balance.EncBalance, 1)[0])

	// 4. Buy 2 x P001 with COMBO. enc_metadata is the encrypted transaction
	// log: only the client can read it back.
	meta, err := contract.EncryptTransactionLog(client, contract.TransactionLog{
		Items: []contract.TransactionItem{{ProductNumber: "P001", Quantity: 2, DiscountNumber: "COMBO"}},
	})
	if err != nil {
		log.Fatal(err)
	}
	encMeta, _ := codec.CiphertextToB64(meta)
	var purchase struct {
		TransactionID string `json:"transaction_id"`
		EncTotal      string `json:"enc_total"`
		EncBalance    string `json:"enc_balance"`
	}
	call("POST", "/accounts/vanessa/transactions", map[string]string{
		"product_id":    "P001",
		"discount_code": "COMBO",
		"enc_quantity":  enc(client, 2),
		"enc_metadata":  encMeta,
	}, &purchase)
	fmt.Printf("total: %.2f, balance: %.2f\n",
		dec(client, purchase.EncTotal, 1)[0], dec(client, purchase.EncBalance, 1)[0])

	// 5. Buy a cart in one request: 1 x P004 (no discount) and 1 x P002 with
	// DISC10. Slot i of enc_quantities is the quantity of items[i]; the server
	// bills every line at once and sums them into slot 0 with rotations.
	cartMeta, err := contract.EncryptTransactionLog(client, contract.TransactionLog{
		Items: []contract.TransactionItem{
			{ProductNumber: "P004", Quantity: 1, DiscountNumber: "NONE"},
			{ProductNumber: "P002", Quantity: 1, DiscountNumber: "DISC10"},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	encCartMeta, _ := codec.CiphertextToB64(cartMeta)
	call("POST", "/accounts/vanessa/transactions/batch", map[string]any{
		"items": []map[string]string{
			{"product_id": "P004"},
			{"product_id": "P002", "discount_code": "DISC10"},
		},
		"enc_quantities": enc(client, 1, 1),
		"enc_metadata":   encCartMeta,
	}, &purchase)
	// only slot 0 of enc_total and enc_balance is meaningful
	fmt.Printf("cart total: %.2f, balance: %.2f\n",
		dec(client, purchase.EncTotal, 1)[0], dec(client, purchase.EncBalance, 1)[0])

	// 6. Read the history back.
	var history struct {
		Transactions []struct {
			EncMetadata string `json:"enc_metadata"`
			CreatedAt   string `json:"created_at"`
		} `json:"transactions"`
	}
	call("GET", "/accounts/vanessa/transactions", nil, &history)
	for _, t := range history.Transactions {
		ct, _ := codec.CiphertextFromB64(t.EncMetadata)
		entry, err := contract.DecryptTransactionLog(client, ct)
		if err != nil {
			log.Fatal(err)
		}
		for _, item := range entry.Items {
			fmt.Printf("product %s, quantity %d, discount %s\n", item.ProductNumber, item.Quantity, item.DiscountNumber)
		}
	}
}
```

Expected output:

```text
activate: activated
balance after top-up: 50000.00
total: 22000.00, balance: 28000.00
cart total: 22500.00, balance: 5500.00
product P001, quantity 2, discount COMBO
product P004, quantity 1, discount NONE
product P002, quantity 1, discount DISC10
```

The total is `12500 × 2 × (1 − 0.1) − 500 = 22000`: product `P001` costs
12 500, and `COMBO` takes 10 % off and then 500. The cart costs
`9000 + 15000 × (1 − 0.1) = 22500`. Running it a second time fails
with `409 account_exists`. Use another `user_id` or delete `server_data/`.

## What happened

| Step | Endpoint | Sent encrypted | Returned encrypted |
|---|---|---|---|
| Activate | [`POST /accounts`](../../api/operations/activate/) | starting balance | balance |
| Top up | [`POST /accounts/{user_id}/topup`](../../api/operations/topup/) | amount | new balance |
| Buy | [`POST /accounts/{user_id}/transactions`](../../api/operations/transact/) | quantity, metadata | bill, new balance |
| Buy a cart | [`POST /accounts/{user_id}/transactions/batch`](../../api/operations/transactbatch/) | quantities (one per slot), metadata | cart total, new balance |
| History | [`GET /accounts/{user_id}/transactions`](../../api/operations/listtransactions/) | – | metadata and bill per entry |

The product IDs and discount codes are sent in plaintext because the server
needs them to look up prices. Everything else is encrypted. A cart holds at
most 16 products, each at most once (see
[CKKS profiles and limits](../profiles/#carts)).

## Helpers used

- [`ckks.Profile.GenKeys`](../../go/pkg/ckks/#Profile.GenKeys) creates the key set.
- [`ckks.PublicKeyset.Parts`](../../go/pkg/ckks/#PublicKeyset.Parts) gives the raw `public_key`, `relin_key` and `galois_keys`.
- [`ckks.ServerCrypto.EncryptVector`](../../go/pkg/ckks/#ServerCrypto.EncryptVector) and
  [`codec.CiphertextToB64`](../../go/pkg/codec/#CiphertextToB64) produce `enc_*` values.
- [`codec.CiphertextFromB64`](../../go/pkg/codec/#CiphertextFromB64) and
  [`ckks.ClientCrypto.DecryptVector`](../../go/pkg/ckks/#ClientCrypto.DecryptVector) read them back.
