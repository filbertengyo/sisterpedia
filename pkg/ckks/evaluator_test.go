package ckks

import (
	"errors"
	"math"
	"slices"
	"testing"
)

var testScalar1 float64 = 5761000
var testScalar2 float64 = 123400

var testVector1 []float64 = []float64{5, 7, 6, 1}
var testVector2 []float64 = []float64{1, 2, 3, 4}

var balance float64 = 514200000
var prices []float64 = []float64{30000, 250000, 12000, 5000, 9500, 1000000}
var quantities []float64 = []float64{1, 3, 2, 7, 5}
var discounts []float64 = []float64{0.5, 0, 0.1, 0.2, 0, 0.8, 0}
var flatcuts []float64 = []float64{0, 0, 4000}

const maxSingleOpErr = 0.005
const maxSingleTxErr = 0.01
const maxCumulativeTxErr = 0.2

const p1OverflowLimit = 2000000000
const p2OverflowLimit = 300000000000

const reps = 10

func TestP1AddCiphertext(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testCiphertextOp(t, "p1",
			func(e Evaluator) coperator[Ciphertext] {
				return e.AddFull
			}, add,
		)
	})
}

func TestP1AddVector(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testVectorOp(t, "p1",
			func(e Evaluator) coperator[[]float64] {
				return e.AddPartial
			}, add,
		)
	})
}

func TestP1AddScalar(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testScalarOp(t, "p1",
			func(e Evaluator) coperator[float64] {
				return e.AddSingle
			}, add,
		)
	})
}

func TestP1SubCiphertext(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testCiphertextOp(t, "p1",
			func(e Evaluator) coperator[Ciphertext] {
				return e.SubFull
			}, sub,
		)
	})
}

func TestP1SubVector(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testVectorOp(t, "p1",
			func(e Evaluator) coperator[[]float64] {
				return e.SubPartial
			}, sub,
		)
	})
}

func TestP1SubScalar(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testScalarOp(t, "p1",
			func(e Evaluator) coperator[float64] {
				return e.SubSingle
			}, sub,
		)
	})
}

func TestP1MulCiphertext(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testCiphertextOp(t, "p1",
			func(e Evaluator) coperator[Ciphertext] {
				return e.MulFull
			}, mul,
		)
	})
}

func TestP1MulVector(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testVectorOp(t, "p1",
			func(e Evaluator) coperator[[]float64] {
				return e.MulPartial
			}, mul,
		)
	})
}

func TestP1MulScalar(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testScalarOp(t, "p1",
			func(e Evaluator) coperator[float64] {
				return e.MulSingle
			}, mul,
		)
	})
}

func TestP2AddCiphertext(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testCiphertextOp(t, "p2",
			func(e Evaluator) coperator[Ciphertext] {
				return e.AddFull
			}, add,
		)
	})
}

func TestP2AddVector(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testVectorOp(t, "p2",
			func(e Evaluator) coperator[[]float64] {
				return e.AddPartial
			}, add,
		)
	})
}

func TestP2AddScalar(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testScalarOp(t, "p2",
			func(e Evaluator) coperator[float64] {
				return e.AddSingle
			}, add,
		)
	})
}

func TestP2SubCiphertext(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testCiphertextOp(t, "p2",
			func(e Evaluator) coperator[Ciphertext] {
				return e.SubFull
			}, sub,
		)
	})
}

func TestP2SubVector(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testVectorOp(t, "p2",
			func(e Evaluator) coperator[[]float64] {
				return e.SubPartial
			}, sub,
		)
	})
}

func TestP2SubScalar(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testScalarOp(t, "p2",
			func(e Evaluator) coperator[float64] {
				return e.SubSingle
			}, sub,
		)
	})
}

func TestP2MulCiphertext(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testCiphertextOp(t, "p2",
			func(e Evaluator) coperator[Ciphertext] {
				return e.MulFull
			}, mul,
		)
	})
}

func TestP2MulVector(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testVectorOp(t, "p2",
			func(e Evaluator) coperator[[]float64] {
				return e.MulPartial
			}, mul,
		)
	})
}

func TestP2MulScalar(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testScalarOp(t, "p2",
			func(e Evaluator) coperator[float64] {
				return e.MulSingle
			}, mul,
		)
	})
}

func TestP1SingleTransaction(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testTransact(t, "p1", 1, maxSingleTxErr)
	})
}

func TestP1CumulativeTransaction(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testTransact(t, "p1", 20, maxCumulativeTxErr)
	})
}

func TestP2SingleTransaction(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testTransact(t, "p2", 1, maxSingleTxErr)
	})
}

func TestP2CumulativeTransaction(t *testing.T) {
	rep(t, reps, func(t *testing.T) {
		testTransact(t, "p2", 20, maxCumulativeTxErr)
	})
}

func TestP1OverflowLimit(t *testing.T) {
	testOverflow(t, "p1", p1OverflowLimit)
}

func TestP2OverflowLimit(t *testing.T) {
	testOverflow(t, "p2", p2OverflowLimit)
}

func getDeps(profile string) (ClientCrypto, Evaluator, error) {
	p, err := GetProfile(profile)
	if err != nil {
		return ClientCrypto{}, Evaluator{}, err
	}

	k, err := p.GenKeys()
	if err != nil {
		return ClientCrypto{}, Evaluator{}, err
	}

	c, err := k.NewClientCrypto()
	if err != nil {
		return ClientCrypto{}, Evaluator{}, err
	}

	e := c.NewEvaluator()

	return c, e, nil
}

type operator func(float64, float64) float64

func vectorOp(a []float64, b []float64, op operator) ([]float64, error) {
	if len(a) != len(b) {
		return nil, errors.New("vector length mismatch")
	}

	res := slices.Clone(a)
	for i, v := range b {
		res[i] = op(res[i], v)
	}

	return res, nil
}

func vectorVerify(cc ClientCrypto, c Ciphertext, v []float64) (bool, error) {
	p, err := cc.DecryptVector(c, len(v))
	if err != nil {
		return false, err
	}

	if len(p) != len(v) {
		return false, errors.New("vector length mismatch")
	}

	for i := range len(p) {
		if math.Abs(p[i]-v[i]) > maxSingleOpErr {
			return false, nil
		}
	}

	return true, nil
}

func scalarVerify(cc ClientCrypto, c Ciphertext, v float64) (bool, error) {
	p, err := cc.DecryptScalar(c)
	if err != nil {
		return false, err
	}

	return math.Abs(p-v) <= maxSingleOpErr, nil
}

func scalarVerifyWith(cc ClientCrypto, c Ciphertext, v float64, t float64) (bool, error) {
	p, err := cc.DecryptScalar(c)
	if err != nil {
		return false, err
	}

	return math.Abs(p-v) <= t, nil
}

func add(a float64, b float64) float64 {
	return a + b
}

func sub(a float64, b float64) float64 {
	return a - b
}

func mul(a float64, b float64) float64 {
	return a * b
}

type coperator[T any] func(Ciphertext, T) (Ciphertext, error)
type copprovider[T any] func(Evaluator) coperator[T]

func testCiphertextOp(t *testing.T, p string, cop copprovider[Ciphertext], op operator) {
	cc, ev, err := getDeps(p)
	if err != nil {
		t.Error(err)
		return
	}

	c1, err := cc.EncryptVector(testVector1)
	if err != nil {
		t.Error(err)
		return
	}

	c2, err := cc.EncryptVector(testVector2)
	if err != nil {
		t.Error(err)
		return
	}

	cres, err := cop(ev)(c1, c2)
	if err != nil {
		t.Error(err)
		return
	}

	vres, err := vectorOp(testVector1, testVector2, op)
	if err != nil {
		t.Error(err)
		return
	}

	valid, err := vectorVerify(cc, cres, vres)
	if err != nil {
		t.Error(err)
		return
	}

	if !valid {
		t.Error("result diverges too far from reference")
		return
	}
}

func testVectorOp(t *testing.T, p string, cop copprovider[[]float64], op operator) {
	cc, ev, err := getDeps(p)
	if err != nil {
		t.Error(err)
		return
	}

	c1, err := cc.EncryptVector(testVector1)
	if err != nil {
		t.Error(err)
		return
	}

	cres, err := cop(ev)(c1, testVector2)
	if err != nil {
		t.Error(err)
		return
	}

	vres, err := vectorOp(testVector1, testVector2, op)
	if err != nil {
		t.Error(err)
		return
	}

	valid, err := vectorVerify(cc, cres, vres)
	if err != nil {
		t.Error(err)
		return
	}

	if !valid {
		t.Error("result diverges too far from reference")
		return
	}
}

func testScalarOp(t *testing.T, p string, cop copprovider[float64], op operator) {
	cc, ev, err := getDeps(p)
	if err != nil {
		t.Error(err)
		return
	}

	c1, err := cc.EncryptScalar(testScalar1)
	if err != nil {
		t.Error(err)
		return
	}

	cres, err := cop(ev)(c1, testScalar2)
	if err != nil {
		t.Error(err)
		return
	}

	vres := op(testScalar1, testScalar2)

	valid, err := scalarVerify(cc, cres, vres)
	if err != nil {
		t.Error(err)
		return
	}

	if !valid {
		t.Error("result diverges too far from reference")
		return
	}
}

func transact(b float64, p float64, q float64, d float64, k float64) float64 {
	return b - (p*q*(1-d) - k)
}

func ctransact(ev Evaluator, c Ciphertext, p float64, q float64, d float64, k float64) (Ciphertext, error) {
	cp, err := ev.sc.EncryptScalar(p)
	if err != nil {
		return Ciphertext{}, err
	}

	cq, err := ev.sc.EncryptScalar(q)
	if err != nil {
		return Ciphertext{}, err
	}

	cc, err := ev.sc.EncryptScalar(1 - d)
	if err != nil {
		return Ciphertext{}, err
	}

	ck, err := ev.sc.EncryptScalar(k)
	if err != nil {
		return Ciphertext{}, err
	}

	c1, err := ev.MulFull(cp, cq)
	if err != nil {
		return Ciphertext{}, err
	}

	c2, err := ev.MulFull(c1, cc)
	if err != nil {
		return Ciphertext{}, err
	}

	c3, err := ev.SubFull(c2, ck)
	if err != nil {
		return Ciphertext{}, err
	}

	c4, err := ev.SubFull(c, c3)
	if err != nil {
		return Ciphertext{}, err
	}

	return c4, nil
}

func testTransact(t *testing.T, p string, n int, l float64) {
	cc, ev, err := getDeps(p)
	if err != nil {
		t.Error(err)
		return
	}

	b := balance
	cb, err := cc.EncryptScalar(b)
	if err != nil {
		t.Error(err)
		return
	}

	for i := range n {
		price := prices[i%len(prices)]
		quantity := quantities[i%len(quantities)]
		discount := discounts[i%len(discounts)]
		flatcut := flatcuts[i%len(flatcuts)]

		b = transact(b, price, quantity, discount, flatcut)
		cb, err = ctransact(ev, cb, price, quantity, discount, flatcut)
		if err != nil {
			t.Error(err)
			return
		}
	}

	valid, err := scalarVerifyWith(cc, cb, b, l)
	if err != nil {
		t.Error(err)
		return
	}

	if !valid {
		t.Error("result diverges too far from reference")
	}
}

func testOverflow(t *testing.T, p string, l float64) {
	cc, ev, err := getDeps(p)
	if err != nil {
		t.Error(err)
		return
	}

	b := balance * 10000
	cb, err := cc.EncryptScalar(b)
	if err != nil {
		t.Error(err)
		return
	}

	max := b
	i := 0

	for max < l {
		price := -prices[i%len(prices)] * 100
		quantity := quantities[i%len(quantities)]
		discount := discounts[i%len(discounts)]
		flatcut := flatcuts[i%len(flatcuts)]

		b = transact(b, price, quantity, discount, flatcut)
		cb, err = ctransact(ev, cb, price, quantity, discount, flatcut)
		if err != nil {
			t.Error(err)
			return
		}

		p, err := cc.DecryptScalar(cb)
		if err != nil {
			t.Error(err)
			return
		}

		if p < max {
			break
		} else {
			max = p
		}

		i++
	}

	if max < l {
		t.Error("overflow limit is lower than expected")
		return
	}
}

func rep(t *testing.T, n int, test func(*testing.T)) {
	for range n {
		test(t)
	}
}
