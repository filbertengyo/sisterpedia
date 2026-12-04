package transact

import (
	"errors"
	"fmt"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// ErrInvalidCart is returned by TransactBatch for an empty cart or one with
// more items than the profile's rotation keys can sum.
var ErrInvalidCart = errors.New("invalid cart")

// MaxCartItems is the largest cart TransactBatch accepts for the profile:
// 2^GaloisKeyCount, the widest inner sum its rotation keys allow.
func MaxCartItems(p ckks.Profile) int {
	return 1 << p.GaloisKeyCount()
}

// TransactBatch evaluates a cart in one pass: slot i of quantities is the
// quantity of item i, billed with terms[i]. Every slot computes
// t_i = (p_i * q_i * (1 - d_i)) - k_i at once, then InnerSum adds slots
// 0..N-1 into slot 0 (N = the smallest power of two >= len(terms)), and the
// total is subtracted from the balance.
//
// The constant vectors hold 0 after the last item, so whatever the client put
// in the unused quantity slots does not reach the total. The other slots of
// the total are not cleared: they hold partial sums and are subtracted from
// the balance too, so only slot 0 of either result is meaningful (accepted
// limitation, docs/SIMD_PLAN.md). Scales and levels work as in Transact.
func TransactBatch(sc ckks.ServerCrypto, ev ckks.Evaluator, balance, quantities ckks.Ciphertext, terms []BillTerms) (Result, error) {
	n := len(terms)
	limit := MaxCartItems(sc.PublicKeyset().Profile())

	if n == 0 || n > limit {
		return Result{}, fmt.Errorf("%w: %d items, at most %d", ErrInvalidCart, n, limit)
	}

	prices := make([]float64, n)
	factors := make([]float64, n)
	fixed := make([]float64, n)

	for i, t := range terms {
		prices[i], factors[i], fixed[i] = t.Price, t.Factor, t.Fixed
	}

	cp, err := sc.EncryptVectorForMul(prices, quantities.Level())
	if err != nil {
		return Result{}, err
	}

	u, err := ev.MulFull(quantities, cp) // c_u = c_q (x) c_p
	if err != nil {
		return Result{}, err
	}

	cd, err := sc.EncryptVectorForMul(factors, u.Level())
	if err != nil {
		return Result{}, err
	}

	v, err := ev.MulFull(u, cd) // c_v = c_u (x) c_d
	if err != nil {
		return Result{}, err
	}

	ck, err := sc.EncryptVectorAt(fixed, v.Level())
	if err != nil {
		return Result{}, err
	}

	lines, err := ev.SubFull(v, ck) // slot i = t_i
	if err != nil {
		return Result{}, err
	}

	width := 1
	for width < n {
		width <<= 1
	}

	total, err := ev.InnerSum(lines, width) // slot 0 = sum of t_i
	if err != nil {
		return Result{}, err
	}

	newBalance, err := ev.SubFull(balance, total)
	if err != nil {
		return Result{}, err
	}

	return Result{Total: total, Balance: newBalance}, nil
}
