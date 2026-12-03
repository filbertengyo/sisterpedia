package handlers_test

// Suite B3.3: Transact E1-E12 over HTTP, on both profiles.
//
//	E1-E5  reference example and the four discount rules
//	E6     negative balance        E7   20 transactions against big.Rat
//	E8     extreme quantities      E9   relinearization key of another account
//	E10    low-level quantity      E11  two concurrent transactions
//	E12    injected store failure

import (
	"context"
	"database/sql"
	"errors"
	"math"
	"math/big"
	"path/filepath"
	"strconv"
	"sync"
	"testing"

	"github.com/filbertengyo/sisterpedia/internal/apiclient"
	"github.com/filbertengyo/sisterpedia/internal/shopclient"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
)

// bill is the exact reference t = (p * q * (1 - d)) - k.
func bill(price int64, quantity int, percent string, fixed int64) float64 {
	d, _ := new(big.Rat).SetString(percent)
	t := new(big.Rat).SetInt64(price * int64(quantity))
	t.Mul(t, new(big.Rat).Sub(big.NewRat(1, 1), d))
	t.Sub(t, new(big.Rat).SetInt64(fixed))
	v, _ := t.Float64()

	return v
}

// account activates a fresh user and tops it up to balance.
func account(t *testing.T, api *apiclient.Client, id, profile string, balance float64) *shopclient.User {
	t.Helper()

	u, err := shopclient.New(api, id, profile)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := u.Activate(context.Background()); err != nil {
		t.Fatal(err)
	}

	if balance != 0 {
		if _, err := u.Topup(context.Background(), balance); err != nil {
			t.Fatal(err)
		}
	}

	return u
}

// transactRequest encrypts a transaction without sending it.
func transactRequest(t *testing.T, u *shopclient.User, product string, quantity int) apiclient.TransactRequest {
	t.Helper()

	q, err := u.EncryptB64(float64(quantity))
	if err != nil {
		t.Fatal(err)
	}

	m, err := u.EncryptMetadataB64(product, quantity, "")
	if err != nil {
		t.Fatal(err)
	}

	return apiclient.TransactRequest{ProductID: product, EncQuantity: q, EncMetadata: m}
}

// snapshot returns the stored balance ciphertext and the history length.
func snapshot(t *testing.T, api *apiclient.Client, id string) (string, int) {
	t.Helper()

	b, err := api.Balance(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}

	h, err := api.History(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}

	return b.EncBalance, len(h.Transactions)
}

func TestTransactSuite(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "shop.db")
	srv := newServerAt(t, dbPath)
	api := apiclient.New(srv.URL)

	for _, profile := range []string{"p1", "p2"} {
		t.Run(profile, func(t *testing.T) {
			runTransactSuite(t, api, dbPath, profile)
		})
	}
}

func runTransactSuite(t *testing.T, api *apiclient.Client, dbPath, profile string) {
	ctx := context.Background()
	id := func(name string) string { return name + "-" + profile }

	// E1-E5: every discount rule, starting from 100000.
	rules := []struct {
		name, product, discount string
		quantity                int
		want                    float64
	}{
		{"E1 reference 12500 x2 COMBO", "P001", "COMBO", 2, 22000},
		{"E2 no discount (code omitted)", "P002", "", 3, bill(15000, 3, "0", 0)},
		{"E3 DISC10", "P003", "DISC10", 2, bill(17500, 2, "0.1", 0)},
		{"E4 FLAT500", "P004", "FLAT500", 4, bill(9000, 4, "0", 500)},
		{"E5 COMBO", "P005", "COMBO", 7, bill(5000, 7, "0.1", 500)},
	}
	for i, c := range rules {
		t.Run(c.name, func(t *testing.T) {
			u := account(t, api, id("e"+strconv.Itoa(i+1)), profile, 100000)

			r, err := u.Transact(ctx, c.product, c.quantity, c.discount)
			if err != nil {
				t.Fatal(err)
			}

			if !near(r.Total, c.want) || !near(r.Balance, 100000-c.want) {
				t.Errorf("total %.6f balance %.6f, want %.2f and %.2f", r.Total, r.Balance, c.want, 100000-c.want)
			}
		})
	}

	t.Run("E6 negative balance", func(t *testing.T) {
		u := account(t, api, id("e6"), profile, 1000)

		r, err := u.Transact(ctx, "P003", 1, "")
		if err != nil {
			t.Fatalf("the server has no sufficiency check and must accept: %v", err)
		}

		if !near(r.Balance, -16500) {
			t.Errorf("balance %.6f, want -16500", r.Balance)
		}
	})

	t.Run("E7 twenty transactions", func(t *testing.T) {
		u := account(t, api, id("e7"), profile, 400000)
		want := 400000.0
		items := []struct {
			product, discount, percent string
			price, fixed               int64
		}{
			{"P001", "COMBO", "0.1", 12500, 500},
			{"P002", "", "0", 15000, 0},
			{"P004", "DISC10", "0.1", 9000, 0},
			{"P005", "FLAT500", "0", 5000, 500},
		}

		for i := range 20 {
			it := items[i%len(items)]
			quantity := 1 + i%3

			r, err := u.Transact(ctx, it.product, quantity, it.discount)
			if err != nil {
				t.Fatal(err)
			}

			total := bill(it.price, quantity, it.percent, it.fixed)
			want -= total

			if !near(r.Total, total) || !near(r.Balance, want) {
				t.Fatalf("transaction %d: total %.6f/%.2f balance %.6f/%.2f", i+1, r.Total, total, r.Balance, want)
			}
		}

		h, err := u.History(ctx)
		if err != nil || len(h) != 20 {
			t.Fatalf("history: %d entries, %v", len(h), err)
		}
	})

	// The server cannot see the quantity, so it cannot validate it. These
	// cases record what really happens; only the client can refuse them.
	t.Run("E8 extreme quantities", func(t *testing.T) {
		u := account(t, api, id("e8"), profile, 100000)

		r, err := u.Transact(ctx, "P001", 40, "")
		if err != nil || !near(r.Total, 500000) || !near(r.Balance, -400000) {
			t.Fatalf("largest subtotal within the client bound: %+v %v", r, err)
		}

		for _, c := range []struct {
			quantity int
			want     float64
		}{{0, bill(12500, 0, "0.1", 500)}, {-1, bill(12500, -1, "0.1", 500)}} {
			v := account(t, api, id("e8q"+strconv.Itoa(c.quantity+1)), profile, 100000)

			r, err := v.Transact(ctx, "P001", c.quantity, "COMBO")
			if err != nil || !near(r.Total, c.want) || !near(r.Balance, 100000-c.want) {
				t.Fatalf("quantity %d: %+v %v", c.quantity, r, err)
			}

			t.Logf("limitation: quantity %d is accepted by the server, total %.2f raises the balance to %.2f", c.quantity, r.Total, r.Balance)
		}

		if _, err := u.EncryptB64(600000); !errors.Is(err, shopclient.ErrValueOutOfRange) {
			t.Errorf("client guard must refuse 600000, got %v", err)
		}

		// bill of 5e9: beyond what p1 can hold at its lowest level
		w := account(t, api, id("e8o"), profile, 0)

		r, err = w.Transact(ctx, "P001", 400000, "")
		if err != nil {
			t.Fatalf("the server cannot detect an overflow: %v", err)
		}

		correct := math.Abs(r.Total-5e9)/5e9 < 1e-6
		t.Logf("bill of 5e9 decrypts to %.2f (correct: %v)", r.Total, correct)

		if want := profile == "p2"; correct != want {
			t.Errorf("bill of 5e9 correct=%v, expected %v on %s", correct, want, profile)
		}
	})

	t.Run("E9 relinearization key of another account", func(t *testing.T) {
		u, err := shopclient.New(api, id("e9"), profile)
		if err != nil {
			t.Fatal(err)
		}

		other, err := shopclient.New(api, id("e9other"), profile)
		if err != nil {
			t.Fatal(err)
		}

		req, err := u.ActivateRequest()
		if err != nil {
			t.Fatal(err)
		}

		otherReq, err := other.ActivateRequest()
		if err != nil {
			t.Fatal(err)
		}

		req.RelinKey = otherReq.RelinKey

		if _, err := api.Activate(ctx, req); err != nil {
			t.Fatalf("a well-formed foreign relinearization key cannot be told apart: %v", err)
		}

		if _, err := u.Topup(ctx, 100000); err != nil {
			t.Fatal(err)
		}

		r, err := u.Transact(ctx, "P001", 2, "COMBO")
		if err != nil {
			t.Fatalf("evaluation runs without error: %v", err)
		}

		t.Logf("E9 observed: accepted without error; total decrypts to %.6g (reference 22000), balance %.6g", r.Total, r.Balance)

		if math.Abs(r.Total-22000) < 1 {
			t.Errorf("a foreign relinearization key should give a wrong total, got %.6f", r.Total)
		}
	})

	t.Run("E10 low-level quantity", func(t *testing.T) {
		u := account(t, api, id("e10"), profile, 100000)
		req := transactRequest(t, u, "P001", 2)
		before, count := snapshot(t, api, u.ID)
		top := u.Keys.Profile().MaxLevel()

		for _, level := range []int{top - 1, 0} {
			low, err := u.Crypto.EncryptScalarAt(2, level)
			if err != nil {
				t.Fatal(err)
			}

			req.EncQuantity, err = codec.CiphertextToB64(low)
			if err != nil {
				t.Fatal(err)
			}

			if _, err := api.Transact(ctx, u.ID, req); !shopclient.IsCode(err, 400, "context_mismatch") {
				t.Errorf("level %d: %v", level, err)
			}
		}

		if after, n := snapshot(t, api, u.ID); after != before || n != count {
			t.Error("a rejected transaction changed the stored data")
		}
	})

	t.Run("E11 two concurrent transactions", func(t *testing.T) {
		u := account(t, api, id("e11"), profile, 100000)
		reqs := []apiclient.TransactRequest{transactRequest(t, u, "P001", 2), transactRequest(t, u, "P005", 3)}

		var wg sync.WaitGroup

		for _, req := range reqs {
			wg.Add(1)

			go func() {
				defer wg.Done()

				if _, err := api.Transact(ctx, u.ID, req); err != nil {
					t.Error(err)
				}
			}()
		}

		wg.Wait()

		balance, err := u.Balance(ctx)
		if err != nil || !near(balance, 100000-25000-15000) {
			t.Errorf("balance %.6f (%v), want 60000: an update was lost", balance, err)
		}

		if _, n := snapshot(t, api, u.ID); n != 2 {
			t.Errorf("history has %d entries, want 2", n)
		}
	})

	// A trigger makes the history insert fail after the balance update of the
	// same SQL transaction, so the update must be rolled back.
	t.Run("E12 injected store failure", func(t *testing.T) {
		u := account(t, api, id("e12"), profile, 100000)
		req := transactRequest(t, u, "P001", 2)
		before, count := snapshot(t, api, u.ID)

		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?_pragma=busy_timeout(5000)")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = db.Close() }()

		_, err = db.ExecContext(ctx, `CREATE TRIGGER inject_failure BEFORE INSERT ON transactions BEGIN SELECT RAISE(ABORT, 'injected'); END`)
		if err != nil {
			t.Fatal(err)
		}

		_, failed := api.Transact(ctx, u.ID, req)

		_, err = db.ExecContext(ctx, `DROP TRIGGER inject_failure`)
		if err != nil {
			t.Fatal(err)
		}

		if !shopclient.IsCode(failed, 500, "internal_error") {
			t.Errorf("injected failure: %v", failed)
		}

		if after, n := snapshot(t, api, u.ID); after != before || n != count {
			t.Error("the failed transaction left a partial update")
		}

		if _, err := api.Transact(ctx, u.ID, req); err != nil {
			t.Errorf("after removing the failure: %v", err)
		}
	})
}
