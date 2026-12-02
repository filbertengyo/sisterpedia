package transact

import (
	"math"
	"testing"

	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

// The bill must come back at exactly the default scale and the balance must
// stay accurate even when it is large, in both profiles.
func TestTransactKeepsDefaultScaleAndPrecision(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			p, err := ckks.GetProfile(name)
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

			ev := sc.NewEvaluator()

			want := 400000.0
			balance, err := cc.EncryptScalar(want)
			if err != nil {
				t.Fatal(err)
			}

			terms := BillTerms{Price: 12500, Factor: 0.9, Fixed: 500}

			for i := 1; i <= 20; i++ {
				quantity, err := cc.EncryptScalar(float64(1 + i%3))
				if err != nil {
					t.Fatal(err)
				}

				res, err := Transact(sc, ev, balance, quantity, terms)
				if err != nil {
					t.Fatal(err)
				}

				if !res.Total.HasDefaultScale() || !res.Balance.HasDefaultScale() {
					t.Fatalf("transaction %d: result is not at the default scale (total 2^%.9f, balance 2^%.9f)", i, res.Total.Log2Scale(), res.Balance.Log2Scale())
				}

				want -= 12500*float64(1+i%3)*0.9 - 500
				balance = res.Balance

				got, err := cc.DecryptScalar(balance)
				if err != nil {
					t.Fatal(err)
				}

				if math.Abs(got-want) > 1e-3 {
					t.Fatalf("transaction %d: balance %.6f, want %.6f (error %.2e)", i, got, want, math.Abs(got-want))
				}
			}
		})
	}
}
