package ckks

import (
	"errors"
	"math"
	"testing"
)

const rotationTolerance = 1e-3

func ramp(n int) []float64 {
	v := make([]float64, n)
	for i := range v {
		v[i] = float64(i + 1)
	}
	return v
}

func checkSlots(t *testing.T, cc ClientCrypto, ct Ciphertext, want []float64, tolerance float64) {
	t.Helper()

	got, err := cc.DecryptVector(ct, len(want))
	if err != nil {
		t.Fatalf("decrypt: %v", err)
	}

	for i := range want {
		if math.Abs(got[i]-want[i]) > tolerance {
			t.Errorf("slot %d = %.6f, want %.6f", i, got[i], want[i])
		}
	}
}

func lowestLevel(t *testing.T, cc ClientCrypto, ev Evaluator, ct Ciphertext) Ciphertext {
	t.Helper()

	ones := make([]float64, cc.Keyset().Profile().Slots())
	for i := range ones {
		ones[i] = 1
	}

	for ct.Level() > 0 {
		one, err := cc.EncryptVectorForMul(ones, ct.Level())
		if err != nil {
			t.Fatal(err)
		}

		ct, err = ev.MulFull(ct, one)
		if err != nil {
			t.Fatal(err)
		}
	}

	return ct
}

func TestRotate(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			cc, ev, err := getDeps(name)
			if err != nil {
				t.Fatal(err)
			}

			limit := 1 << cc.Keyset().Profile().GaloisKeyCount()
			input := ramp(2 * limit)

			fresh, err := cc.EncryptVector(input)
			if err != nil {
				t.Fatal(err)
			}

			low := lowestLevel(t, cc, ev, fresh)

			for _, ct := range []Ciphertext{fresh, low} {
				for k := 0; k < limit; k++ {
					rotated, err := ev.Rotate(ct, k)
					if err != nil {
						t.Fatalf("level %d, Rotate by %d: %v", ct.Level(), k, err)
					}

					if rotated.Level() != ct.Level() {
						t.Errorf("Rotate by %d changed the level from %d to %d", k, ct.Level(), rotated.Level())
					}

					checkSlots(t, cc, rotated, input[k:], rotationTolerance)
				}
			}

			checkSlots(t, cc, fresh, input, rotationTolerance)

			for _, k := range []int{-1, limit, limit + 1} {
				if _, err := ev.Rotate(fresh, k); !errors.Is(err, ErrInvalidArgument) {
					t.Errorf("Rotate by %d: got %v, want ErrInvalidArgument", k, err)
				}
			}
		})
	}
}

func TestRotateWrapsAround(t *testing.T) {
	cc, ev, err := getDeps("p1")
	if err != nil {
		t.Fatal(err)
	}

	slots := cc.Keyset().Profile().Slots()
	input := make([]float64, slots)
	input[0] = 7

	ct, err := cc.EncryptVector(input)
	if err != nil {
		t.Fatal(err)
	}

	rotated, err := ev.Rotate(ct, 3)
	if err != nil {
		t.Fatal(err)
	}

	got, err := cc.DecryptVector(rotated, slots)
	if err != nil {
		t.Fatal(err)
	}

	if math.Abs(got[slots-3]-7) > rotationTolerance || math.Abs(got[0]) > rotationTolerance {
		t.Errorf("slot 0 should move to slot %d: got %.6f there and %.6f in slot 0", slots-3, got[slots-3], got[0])
	}
}

func TestInnerSum(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			cc, ev, err := getDeps(name)
			if err != nil {
				t.Fatal(err)
			}

			limit := 1 << cc.Keyset().Profile().GaloisKeyCount()

			for n := 1; n <= limit; n <<= 1 {
				input := ramp(n)

				ct, err := cc.EncryptVector(input)
				if err != nil {
					t.Fatal(err)
				}

				for _, c := range []Ciphertext{ct, lowestLevel(t, cc, ev, ct)} {
					sum, err := ev.InnerSum(c, n)
					if err != nil {
						t.Fatalf("InnerSum(%d) at level %d: %v", n, c.Level(), err)
					}

					if sum.Level() != c.Level() {
						t.Errorf("InnerSum(%d) changed the level from %d to %d", n, c.Level(), sum.Level())
					}

					want := make([]float64, n)
					for i := range want {
						for j := i; j < n; j++ {
							want[i] += input[j]
						}
					}

					checkSlots(t, cc, sum, want, rotationTolerance)
				}
			}

			ct, err := cc.EncryptVector(ramp(4))
			if err != nil {
				t.Fatal(err)
			}

			for _, n := range []int{-1, 0, 3, 6, limit + 1, limit * 2} {
				if _, err := ev.InnerSum(ct, n); !errors.Is(err, ErrInvalidArgument) {
					t.Errorf("InnerSum(%d): got %v, want ErrInvalidArgument", n, err)
				}
			}
		})
	}
}

func TestRotationRejectsForeignCiphertext(t *testing.T) {
	_, ev, err := getDeps("p1")
	if err != nil {
		t.Fatal(err)
	}

	other, _, err := getDeps("p2")
	if err != nil {
		t.Fatal(err)
	}

	ct, err := other.EncryptVector(ramp(4))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := ev.Rotate(ct, 1); !errors.Is(err, ErrInvalidCiphertext) {
		t.Errorf("Rotate on a p2 ciphertext: got %v, want ErrInvalidCiphertext", err)
	}

	if _, err := ev.InnerSum(ct, 2); !errors.Is(err, ErrInvalidCiphertext) {
		t.Errorf("InnerSum on a p2 ciphertext: got %v, want ErrInvalidCiphertext", err)
	}
}

func TestEncryptVectorForMul(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			cc, ev, err := getDeps(name)
			if err != nil {
				t.Fatal(err)
			}

			p := cc.Keyset().Profile()
			quantities := []float64{1, 3, 2, 7}
			prices := []float64{12500, 15000, 9999.5, 250}

			q, err := cc.EncryptVector(quantities)
			if err != nil {
				t.Fatal(err)
			}

			c, err := cc.EncryptVectorForMul(prices, q.Level())
			if err != nil {
				t.Fatal(err)
			}

			product, err := ev.MulFull(q, c)
			if err != nil {
				t.Fatal(err)
			}

			if !product.HasDefaultScale() {
				t.Errorf("product scale is 2^%.9f, want exactly 2^%d", product.Log2Scale(), p.LogDefaultScale())
			}

			want := make([]float64, len(prices))
			for i := range want {
				want[i] = quantities[i] * prices[i]
			}
			checkSlots(t, cc, product, want, 1e-2)

			if _, err := cc.EncryptVectorForMul(prices, 0); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("level 0: got %v, want ErrInvalidArgument", err)
			}

			if _, err := cc.EncryptVectorForMul(prices, p.MaxLevel()+1); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("level above max: got %v, want ErrInvalidArgument", err)
			}

			if _, err := cc.EncryptVectorForMul(make([]float64, p.Slots()+1), 1); !errors.Is(err, ErrInvalidArgument) {
				t.Errorf("too many values: got %v, want ErrInvalidArgument", err)
			}
		})
	}
}

func TestCartBill(t *testing.T) {
	for _, name := range []string{"p1", "p2"} {
		t.Run(name, func(t *testing.T) {
			cc, ev, err := getDeps(name)
			if err != nil {
				t.Fatal(err)
			}

			n := 1 << cc.Keyset().Profile().GaloisKeyCount()
			quantities := make([]float64, n)
			prices := make([]float64, n)
			factors := make([]float64, n)
			fixed := make([]float64, n)

			var total float64
			for i := range n {
				quantities[i] = float64(i%3 + 1)
				prices[i] = float64(1000 + 500*i)
				factors[i] = 1 - []float64{0, 0.1, 0, 0.25}[i%4]
				fixed[i] = []float64{0, 0, 500, 0}[i%4]
				total += quantities[i]*prices[i]*factors[i] - fixed[i]
			}

			const startBalance = 400000

			balance, err := cc.EncryptScalar(startBalance)
			if err != nil {
				t.Fatal(err)
			}

			q, err := cc.EncryptVector(quantities)
			if err != nil {
				t.Fatal(err)
			}

			cp, err := cc.EncryptVectorForMul(prices, q.Level())
			if err != nil {
				t.Fatal(err)
			}

			u, err := ev.MulFull(q, cp)
			if err != nil {
				t.Fatal(err)
			}

			cd, err := cc.EncryptVectorForMul(factors, u.Level())
			if err != nil {
				t.Fatal(err)
			}

			v, err := ev.MulFull(u, cd)
			if err != nil {
				t.Fatal(err)
			}

			ck, err := cc.EncryptVectorAt(fixed, v.Level())
			if err != nil {
				t.Fatal(err)
			}

			items, err := ev.SubFull(v, ck)
			if err != nil {
				t.Fatal(err)
			}

			ct, err := ev.InnerSum(items, n)
			if err != nil {
				t.Fatal(err)
			}

			newBalance, err := ev.SubFull(balance, ct)
			if err != nil {
				t.Fatal(err)
			}

			if ok, err := scalarVerifyWith(cc, ct, total, maxSingleTxErr); err != nil || !ok {
				got, _ := cc.DecryptScalar(ct)
				t.Errorf("cart total = %.6f, want %.6f (%v)", got, total, err)
			}

			if ok, err := scalarVerifyWith(cc, newBalance, startBalance-total, maxSingleTxErr); err != nil || !ok {
				got, _ := cc.DecryptScalar(newBalance)
				t.Errorf("balance = %.6f, want %.6f (%v)", got, startBalance-total, err)
			}
		})
	}
}
