//go:build e2e

package e2e

import (
	"fmt"
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/filbertengyo/sisterpedia/internal/shopclient"
)

// BatchRow is one compared value of U14 (batch.csv): a cart bought in one
// batch request or line by line.
type BatchRow struct {
	Profile  string
	Cart     string
	Lines    int
	Mode     string // batch | single
	Value    string // total | balance
	Expected *big.Rat
	Actual   float64
	Err      ErrResult
}

// BatchSummary is one row of the U14 table in RESULTS.md.
type BatchSummary struct {
	Profile, Cart               string
	Lines, Width                int
	Discounts                   string
	Expected                    *big.Rat
	BatchTotal, SingleTotal     ErrResult
	BatchBalance, SingleBalance ErrResult
	HistoryOK                   bool
	Pass                        bool
}

type batchCart struct {
	Name    string    `json:"name"`
	Initial string    `json:"initial_topup"`
	Items   []txInput `json:"items"`
}

func innerSumWidth(n int) int {
	w := 1
	for w < n {
		w <<= 1
	}
	return w
}

// U14: carts of 2, 3, 4 and 8 lines with different products, quantities and
// every discount kind. Each cart is bought twice from the same starting
// balance, on two fresh accounts: once as one batch request (SIMD) and once
// line by line through the single-product endpoint. Both cart totals and
// balances are compared with the exact reference, and the batch history must
// hold one entry with every line in order.
func TestU14BatchSizes(t *testing.T) {
	var data struct {
		Carts []batchCart `json:"u14_carts"`
	}
	loadJSON(t, "functional.json", &data)
	if len(data.Carts) == 0 {
		t.Fatal("no u14_carts in functional.json")
	}
	forProfiles(t, func(t *testing.T, profile string) {
		var sizes []string
		for _, c := range data.Carts {
			sizes = append(sizes, fmt.Sprintf("%s (%d baris)", c.Name, len(c.Items)))
		}
		r := newRecord("U14", "Transaksi batch per ukuran keranjang", profile,
			"keranjang "+strings.Join(sizes, ", ")+" dari tests/data/functional.json (produk, kuantitas 1-5, dan keempat jenis diskon berbeda); tiap keranjang dibeli sekali sebagai batch dan sekali baris demi baris, masing-masing dengan akun baru",
			fmt.Sprintf("Untuk setiap ukuran: total keranjang dan saldo slot 0 sesuai acuan (e_abs <= %g), sama baiknya dengan pembelian satu per satu; riwayat batch berisi satu entri dengan semua baris berurutan", ToleranceMoney))
		pass := true
		worst := 0.0
		for ci, c := range data.Carts {
			s := runBatchCart(t, r, profile, ci, c)
			pass = pass && s.Pass
			worst = math.Max(worst, math.Max(s.BatchTotal.Abs, s.BatchBalance.Abs))
		}
		r.Actual = fmt.Sprintf("%d keranjang, semua sesuai acuan dan riwayat cocok: %v; max e_abs batch %s", len(data.Carts), pass, fmtE(worst))
		r.Pass = pass && r.allWithin()
		if !r.Pass {
			t.Errorf("U14 %s: %s", profile, r.Actual)
		}
	})
}

func runBatchCart(t *testing.T, r *Record, profile string, ci int, c batchCart) BatchSummary {
	t.Helper()
	n := len(c.Items)
	sum := BatchSummary{Profile: profile, Cart: c.Name, Lines: n, Width: innerSumWidth(n)}
	codes := map[string]bool{}
	var codeList []string
	cart := make([]shopclient.CartItem, n)
	for i, x := range c.Items {
		cart[i] = shopclient.CartItem{ProductID: x.ProductID, Quantity: x.Quantity, DiscountCode: x.DiscountCode}
		if !codes[x.DiscountCode] {
			codes[x.DiscountCode] = true
			codeList = append(codeList, x.DiscountCode)
		}
	}
	sum.Discounts = strings.Join(codeList, ", ")

	batchUser := activeUser(t, uid(fmt.Sprintf("u14b%d", ci), profile), profile)
	singleUser := activeUser(t, uid(fmt.Sprintf("u14s%d", ci), profile), profile)
	for _, u := range []*shopclient.User{batchUser, singleUser} {
		if err := u.LoadCatalog(ctx()); err != nil {
			t.Fatal(err)
		}
		if _, err := u.Topup(ctx(), amount(c.Initial)); err != nil {
			t.Fatal(err)
		}
	}

	bills := make([]*big.Rat, n)
	total := new(big.Rat)
	for i, x := range c.Items {
		p, d, k := catalogTerms(t, batchUser.Catalog, x.ProductID, x.DiscountCode)
		bills[i] = refBill(p, x.Quantity, d, k)
		total.Add(total, bills[i])
	}
	balance := new(big.Rat).Sub(rat(c.Initial), total)
	sum.Expected = total

	add := func(mode, value string, want *big.Rat, got float64) ErrResult {
		label := fmt.Sprintf("%s (%d baris) %s: %s", c.Name, n, map[string]string{"batch": "batch", "single": "satu per satu"}[mode], map[string]string{"total": "total keranjang", "balance": "saldo"}[value])
		r.measure(label, want, got)
		e := errOf(want, got)
		rec.Lock()
		rec.batchRows = append(rec.batchRows, BatchRow{Profile: profile, Cart: c.Name, Lines: n, Mode: mode, Value: value, Expected: new(big.Rat).Set(want), Actual: got, Err: e})
		rec.Unlock()
		return e
	}

	// one batch request
	res, err := batchUser.TransactBatch(ctx(), cart)
	if err != nil {
		t.Fatalf("%s batch: %v", c.Name, err)
	}
	sum.BatchTotal = add("batch", "total", total, res.Total)
	sum.BatchBalance = add("batch", "balance", balance, res.Balance)
	r.step("%s: topup %s, lalu POST /accounts/{id}/transactions/batch dengan %d baris (InnerSum atas %d slot)", c.Name, c.Initial, n, sum.Width)

	// the same lines, one request each
	singleTotal := 0.0
	var last shopclient.TransactResult
	for _, x := range c.Items {
		last, err = singleUser.Transact(ctx(), x.ProductID, x.Quantity, x.DiscountCode)
		if err != nil {
			t.Fatalf("%s single %s: %v", c.Name, x.ProductID, err)
		}
		singleTotal += last.Total
	}
	sum.SingleTotal = add("single", "total", total, singleTotal)
	sum.SingleBalance = add("single", "balance", balance, last.Balance)
	r.step("%s: akun kedua, topup %s, lalu %d x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah %d tagihan terdekripsi)", c.Name, c.Initial, n, n)

	// the batch is one history entry holding every line in order
	h, err := batchUser.History(ctx())
	if err != nil {
		t.Fatal(err)
	}
	sum.HistoryOK = len(h) == 1 && len(h[0].Items) == n && !h[0].Uncertain
	if sum.HistoryOK {
		for i, x := range c.Items {
			if h[0].Items[i] != (shopclient.HistoryItem{ProductID: x.ProductID, Quantity: x.Quantity, DiscountCode: x.DiscountCode}) {
				sum.HistoryOK = false
			}
		}
	}
	hs, err := singleUser.History(ctx())
	if err != nil {
		t.Fatal(err)
	}
	r.step("%s: riwayat batch %d entri (%d baris, cocok: %v); riwayat satu per satu %d entri", c.Name, len(h), func() int {
		if len(h) > 0 {
			return len(h[0].Items)
		}
		return 0
	}(), sum.HistoryOK, len(hs))

	sum.Pass = sum.HistoryOK && len(hs) == n
	for _, e := range []ErrResult{sum.BatchTotal, sum.BatchBalance, sum.SingleTotal, sum.SingleBalance} {
		if e.Abs > ToleranceMoney {
			sum.Pass = false
		}
	}
	if !sum.Pass {
		t.Errorf("U14 %s %s: batch total e_abs %s, balance e_abs %s, history ok %v, single entries %d",
			profile, c.Name, fmtE(sum.BatchTotal.Abs), fmtE(sum.BatchBalance.Abs), sum.HistoryOK, len(hs))
	}
	rec.Lock()
	rec.batchSummaries = append(rec.batchSummaries, sum)
	rec.Unlock()
	return sum
}
