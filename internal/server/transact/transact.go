// Package transact implements the homomorphic business logic of the shop on
// ciphertexts only: Topup (c_b (+) c_amount), Transact (bill evaluation
// with two ciphertext-ciphertext multiplications, then c_b (-) c_t) and
// TransactBatch (the same bill on every slot of a cart, summed with
// rotations).
// It never has access to a secret key and never decrypts.
package transact

import (
	"github.com/filbertengyo/sisterpedia/internal/server/catalog"
	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// BillTerms are the plaintext bill terms the server encrypts under the user's
// public key: p, (1 - d) and k.
type BillTerms struct {
	Price  float64
	Factor float64
	Fixed  float64
}

// Terms converts a product and a discount rule into the bill terms.
func Terms(p catalog.Product, d catalog.Discount) BillTerms {
	return BillTerms{Price: p.BasePrice, Factor: 1 - d.Percent, Fixed: d.Fixed}
}

// Topup returns the new balance c_b (+) c_amount.
func Topup(ev ckks.Evaluator, balance, amount ckks.Ciphertext) (ckks.Ciphertext, error) {
	return ev.AddFull(balance, amount)
}

// Result is the outcome of a transaction evaluation.
type Result struct {
	Total   ckks.Ciphertext // c_t
	Balance ckks.Ciphertext // c_b' = c_b (-) c_t
}

// Transact evaluates t = (p * q * (1 - d)) - k on the encrypted quantity and
// subtracts it from the encrypted balance. There is no sufficiency check:
// the balance may become negative and only the client can see it.
//
// The constants p and (1 - d) are encrypted with the user's public key, each
// at the level of the ciphertext it multiplies and at the scale of the prime
// the following rescale divides by (EncryptScalarForMul). Every product and
// the total therefore come back at exactly the default scale, which keeps the
// final subtraction from the balance free of scale-mismatch error. The
// result is two levels below the fresh ciphertexts; k is encrypted directly
// at that level.
func Transact(sc ckks.ServerCrypto, ev ckks.Evaluator, balance, quantity ckks.Ciphertext, terms BillTerms) (Result, error) {
	cp, err := sc.EncryptScalarForMul(terms.Price, quantity.Level())
	if err != nil {
		return Result{}, err
	}

	u, err := ev.MulFull(quantity, cp) // c_u = c_q (x) c_p
	if err != nil {
		return Result{}, err
	}

	cd, err := sc.EncryptScalarForMul(terms.Factor, u.Level())
	if err != nil {
		return Result{}, err
	}

	v, err := ev.MulFull(u, cd) // c_v = c_u (x) c_d
	if err != nil {
		return Result{}, err
	}

	ck, err := sc.EncryptScalarAt(terms.Fixed, v.Level())
	if err != nil {
		return Result{}, err
	}

	total, err := ev.SubFull(v, ck) // c_t = c_v (-) c_k
	if err != nil {
		return Result{}, err
	}

	newBalance, err := ev.SubFull(balance, total) // c_b' = c_b (-) c_t
	if err != nil {
		return Result{}, err
	}

	return Result{Total: total, Balance: newBalance}, nil
}
