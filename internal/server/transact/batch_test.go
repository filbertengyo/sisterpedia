package transact

import (
	"errors"
	"math"
	"testing"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

type deps struct {
	cc ckks.ClientCrypto
	sc ckks.ServerCrypto
	ev ckks.Evaluator
}

func newDeps(t *testing.T, profile string) deps {
	t.Helper()

	p, err := ckks.GetProfile(profile)
	if err != nil {
		t.Fatal(err)
	}

	ks, err := p.GenKeys()
	if err != nil {
		t.Fatal(err)
	}

	cc, err := ks.NewClientCrypto()
	if err != nil {
		t.Fatal(err)
	}

	sc, err := ks.ExportPublic().NewServerCrypto()
	if err != nil {
		t.Fatal(err)
	}

	return deps{cc: cc, sc: sc, ev: sc.NewEvaluator()}
}

var termsByRule = []BillTerms{
	{Price: 12500, Factor: 0.9, Fixed: 500}, // COMBO
	{Price: 15000, Factor: 1, Fixed: 0},     // NONE
	{Price: 17500, Factor: 0.9, Fixed: 0},   // DISC10
	{Price: 9000, Factor: 1, Fixed: 500},    // FLAT500
}

func cart(n int) ([]float64, []BillTerms, float64) {
	quantities := make([]float64, n)
	terms := make([]BillTerms, n)

	var total float64

	for i := range n {
		quantities[i] = float64(1 + i%3)
		terms[i] = termsByRule[i%len(termsByRule)]
		terms[i].Price += float64(250 * i)
		total += terms[i].Price*quantities[i]*terms[i].Factor - terms[i].Fixed
	}

	return quantities, terms, total
}

func decrypt(t *testing.T, cc ckks.ClientCrypto, ct ckks.Ciphertext) float64 {
	t.Helper()

	v, err := cc.DecryptScalar(ct)
	if err != nil {
		t.Fatal(err)
	}

	return v
}

func TestTransactBatch(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			d := newDeps(t, name)
			limit := MaxCartItems(d.sc.PublicKeyset().Profile())

			if limit != 16 {
				t.Fatalf("MaxCartItems = %d, want 16", limit)
			}

			for _, n := range []int{1, 2, 3, 5, limit} {
				quantities, terms, want := cart(n)

				balance, err := d.cc.EncryptScalar(400000)
				if err != nil {
					t.Fatal(err)
				}

				q, err := d.cc.EncryptVector(quantities)
				if err != nil {
					t.Fatal(err)
				}

				res, err := TransactBatch(d.sc, d.ev, balance, q, terms)
				if err != nil {
					t.Fatalf("%d items: %v", n, err)
				}

				if !res.Total.HasDefaultScale() || !res.Balance.HasDefaultScale() {
					t.Errorf("%d items: result is not at the default scale", n)
				}

				if got := decrypt(t, d.cc, res.Total); math.Abs(got-want) > 1e-2 {
					t.Errorf("%d items: total %.6f, want %.2f", n, got, want)
				}

				if got := decrypt(t, d.cc, res.Balance); math.Abs(got-(400000-want)) > 1e-2 {
					t.Errorf("%d items: balance %.6f, want %.2f", n, got, 400000-want)
				}
			}
		})
	}
}

func TestTransactBatchMatchesTransact(t *testing.T) {
	d := newDeps(t, "p1")
	quantities, terms, _ := cart(3)

	balance, err := d.cc.EncryptScalar(100000)
	if err != nil {
		t.Fatal(err)
	}

	var singles float64

	for i := range terms {
		q, err := d.cc.EncryptScalar(quantities[i])
		if err != nil {
			t.Fatal(err)
		}

		one, err := TransactBatch(d.sc, d.ev, balance, q, terms[i:i+1])
		if err != nil {
			t.Fatal(err)
		}

		single, err := Transact(d.sc, d.ev, balance, q, terms[i])
		if err != nil {
			t.Fatal(err)
		}

		a, b := decrypt(t, d.cc, one.Total), decrypt(t, d.cc, single.Total)
		if math.Abs(a-b) > 1e-2 {
			t.Errorf("item %d: cart of one %.6f, Transact %.6f", i, a, b)
		}

		singles += b
	}

	q, err := d.cc.EncryptVector(quantities)
	if err != nil {
		t.Fatal(err)
	}

	batch, err := TransactBatch(d.sc, d.ev, balance, q, terms)
	if err != nil {
		t.Fatal(err)
	}

	if got := decrypt(t, d.cc, batch.Total); math.Abs(got-singles) > 1e-2 {
		t.Errorf("batch total %.6f, sum of single bills %.6f", got, singles)
	}
}

func TestTransactBatchIgnoresUnusedSlots(t *testing.T) {
	d := newDeps(t, "p1")
	quantities, terms, want := cart(3)

	padded := append(append([]float64{}, quantities...), 1000, 7, 400000)
	for len(padded) < 40 {
		padded = append(padded, 99)
	}

	balance, err := d.cc.EncryptScalar(0)
	if err != nil {
		t.Fatal(err)
	}

	q, err := d.cc.EncryptVector(padded)
	if err != nil {
		t.Fatal(err)
	}

	res, err := TransactBatch(d.sc, d.ev, balance, q, terms)
	if err != nil {
		t.Fatal(err)
	}

	if got := decrypt(t, d.cc, res.Total); math.Abs(got-want) > 1e-2 {
		t.Errorf("total %.6f, want %.2f", got, want)
	}
}

func TestTransactBatchThenTransact(t *testing.T) {
	d := newDeps(t, "p1")
	quantities, terms, want := cart(4)

	balance, err := d.cc.EncryptScalar(300000)
	if err != nil {
		t.Fatal(err)
	}

	q, err := d.cc.EncryptVector(quantities)
	if err != nil {
		t.Fatal(err)
	}

	res, err := TransactBatch(d.sc, d.ev, balance, q, terms)
	if err != nil {
		t.Fatal(err)
	}

	one, err := d.cc.EncryptScalar(2)
	if err != nil {
		t.Fatal(err)
	}

	res, err = Transact(d.sc, d.ev, res.Balance, one, termsByRule[0])
	if err != nil {
		t.Fatal(err)
	}

	amount, err := d.cc.EncryptScalar(1000)
	if err != nil {
		t.Fatal(err)
	}

	bal, err := Topup(d.ev, res.Balance, amount)
	if err != nil {
		t.Fatal(err)
	}

	expected := 300000 - want - 22000 + 1000
	if got := decrypt(t, d.cc, bal); math.Abs(got-expected) > 1e-2 {
		t.Errorf("balance %.6f, want %.2f", got, expected)
	}
}

func TestTransactBatchRejectsBadCarts(t *testing.T) {
	d := newDeps(t, "p1")
	limit := MaxCartItems(d.sc.PublicKeyset().Profile())

	balance, err := d.cc.EncryptScalar(0)
	if err != nil {
		t.Fatal(err)
	}

	q, err := d.cc.EncryptVector([]float64{1})
	if err != nil {
		t.Fatal(err)
	}

	_, terms, _ := cart(limit + 1)

	for _, n := range []int{0, limit + 1} {
		if _, err := TransactBatch(d.sc, d.ev, balance, q, terms[:n]); !errors.Is(err, ErrInvalidCart) {
			t.Errorf("%d items: got %v, want ErrInvalidCart", n, err)
		}
	}
}
