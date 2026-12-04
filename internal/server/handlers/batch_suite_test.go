package handlers_test

// Suite for POST /accounts/{user_id}/transactions/batch (transactBatch), on
// both profiles.
//
//	B1  two items, mixed discounts, one history entry
//	B2  full cart (16 items) against big.Rat
//	B3  cart of one equals transact
//	B4  batch and single purchases mixed on one account
//	B5  invalid_cart: empty, too many, duplicate product
//	B6  unknown product or discount, with the item index
//	B7  malformed requests (invalid_json)
//	B8  unusable enc_quantities (context_mismatch, secret key)
//	B9  injected store failure rolls back
//	B10 concurrent batch purchases
//	B11 method not allowed

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/filbertengyo/sisterpedia/internal/apiclient"
	"github.com/filbertengyo/sisterpedia/internal/shopclient"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
)

var rules = map[string]struct {
	percent string
	fixed   int64
}{"": {"0", 0}, "NONE": {"0", 0}, "DISC10": {"0.1", 0}, "FLAT500": {"0", 500}, "COMBO": {"0.1", 500}}

var prices = map[string]int64{
	"P001": 12500, "P002": 15000, "P003": 17500, "P004": 9000, "P005": 5000, "P006": 35000,
	"P007": 20000, "P008": 25000, "P009": 27500, "P010": 30000, "P011": 22500, "P012": 32500,
	"P013": 35000, "P014": 20000, "P015": 25000, "P016": 27500, "P017": 30000,
}

func lines(items ...shopclient.CartItem) ([]shopclient.CartItem, float64) {
	var total float64

	for _, it := range items {
		r := rules[it.DiscountCode]
		total += bill(prices[it.ProductID], it.Quantity, r.percent, r.fixed)
	}

	return items, total
}

func historyItems(items []shopclient.CartItem) []shopclient.HistoryItem {
	out := make([]shopclient.HistoryItem, len(items))

	for i, it := range items {
		code := it.DiscountCode
		if code == "" {
			code = "NONE"
		}

		out[i] = shopclient.HistoryItem{ProductID: it.ProductID, Quantity: it.Quantity, DiscountCode: code}
	}

	return out
}

func sameItems(a, b []shopclient.HistoryItem) bool {
	if len(a) != len(b) {
		return false
	}

	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}

	return true
}

func TestTransactBatchSuite(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "shop.db")
	srv := newServerAt(t, dbPath)
	api := apiclient.New(srv.URL)

	for _, profile := range []string{"p1", "p2"} {
		t.Run(profile, func(t *testing.T) {
			runBatchSuite(t, srv.URL, api, dbPath, profile)
		})
	}
}

func runBatchSuite(t *testing.T, url string, api *apiclient.Client, dbPath, profile string) {
	ctx := context.Background()
	id := func(name string) string { return name + "-" + profile }
	discounts := []string{"COMBO", "", "DISC10", "FLAT500"}

	t.Run("B1 two items", func(t *testing.T) {
		u := account(t, api, id("b1"), profile, 100000)
		cart, want := lines(
			shopclient.CartItem{ProductID: "P001", Quantity: 2, DiscountCode: "COMBO"},
			shopclient.CartItem{ProductID: "P004", Quantity: 1},
		)

		r, err := u.TransactBatch(ctx, cart)
		if err != nil {
			t.Fatal(err)
		}

		if want != 31000 || !near(r.Total, want) || !near(r.Balance, 100000-want) {
			t.Errorf("total %.6f balance %.6f, want %.2f and %.2f", r.Total, r.Balance, want, 100000-want)
		}

		h, err := u.History(ctx)
		if err != nil {
			t.Fatal(err)
		}

		if len(h) != 1 || h[0].TransactionID != r.TransactionID || !sameItems(h[0].Items, historyItems(cart)) || h[0].Uncertain || !near(h[0].Total, want) {
			t.Errorf("history: %+v", h)
		}

		if b, err := u.Balance(ctx); err != nil || !near(b, 100000-want) {
			t.Errorf("stored balance %.6f (%v)", b, err)
		}
	})

	t.Run("B2 full cart", func(t *testing.T) {
		u := account(t, api, id("b2"), profile, 400000)

		var items []shopclient.CartItem
		for i := range 16 {
			items = append(items, shopclient.CartItem{
				ProductID: fmt.Sprintf("P%03d", i+1), Quantity: 1 + i%3, DiscountCode: discounts[i%len(discounts)],
			})
		}

		cart, want := lines(items...)

		r, err := u.TransactBatch(ctx, cart)
		if err != nil {
			t.Fatal(err)
		}

		if !near(r.Total, want) || !near(r.Balance, 400000-want) {
			t.Errorf("total %.6f balance %.6f, want %.2f and %.2f", r.Total, r.Balance, want, 400000-want)
		}

		h, err := u.History(ctx)
		if err != nil || len(h) != 1 || !sameItems(h[0].Items, historyItems(cart)) {
			t.Errorf("history: %+v %v", h, err)
		}
	})

	t.Run("B3 cart of one equals transact", func(t *testing.T) {
		a := account(t, api, id("b3a"), profile, 100000)
		b := account(t, api, id("b3b"), profile, 100000)

		single, err := a.Transact(ctx, "P005", 7, "COMBO")
		if err != nil {
			t.Fatal(err)
		}

		batch, err := b.TransactBatch(ctx, []shopclient.CartItem{{ProductID: "P005", Quantity: 7, DiscountCode: "COMBO"}})
		if err != nil {
			t.Fatal(err)
		}

		if !near(single.Total, batch.Total) || !near(single.Balance, batch.Balance) {
			t.Errorf("transact %+v, batch of one %+v", single, batch)
		}
	})

	t.Run("B4 batch and single purchases mixed", func(t *testing.T) {
		u := account(t, api, id("b4"), profile, 300000)
		want := 300000.0

		for round := range 3 {
			cart, total := lines(
				shopclient.CartItem{ProductID: "P002", Quantity: 1 + round, DiscountCode: "DISC10"},
				shopclient.CartItem{ProductID: "P003", Quantity: 1},
				shopclient.CartItem{ProductID: "P005", Quantity: 2, DiscountCode: "FLAT500"},
			)

			r, err := u.TransactBatch(ctx, cart)
			if err != nil {
				t.Fatal(err)
			}

			want -= total
			if !near(r.Total, total) || !near(r.Balance, want) {
				t.Fatalf("round %d batch: total %.6f/%.2f balance %.6f/%.2f", round, r.Total, total, r.Balance, want)
			}

			s, err := u.Transact(ctx, "P001", 1, "COMBO")
			if err != nil {
				t.Fatal(err)
			}

			want -= 10750
			if !near(s.Balance, want) {
				t.Fatalf("round %d single: balance %.6f/%.2f", round, s.Balance, want)
			}

			bal, err := u.Topup(ctx, 5000)
			if err != nil {
				t.Fatal(err)
			}

			want += 5000
			if !near(bal, want) {
				t.Fatalf("round %d topup: balance %.6f/%.2f", round, bal, want)
			}
		}

		h, err := u.History(ctx)
		if err != nil || len(h) != 6 {
			t.Fatalf("history: %d entries, %v", len(h), err)
		}

		for i, e := range h {
			if n := 3 - 2*(i%2); len(e.Items) != n {
				t.Errorf("history entry %d has %d items, want %d", i, len(e.Items), n)
			}
		}
	})

	u := account(t, api, id("b5"), profile, 100000)
	good, err := u.TransactBatchRequest([]shopclient.CartItem{{ProductID: "P001", Quantity: 1}, {ProductID: "P002", Quantity: 1}})
	if err != nil {
		t.Fatal(err)
	}

	before, count := snapshot(t, api, u.ID)
	unchanged := func(t *testing.T) {
		t.Helper()

		if after, n := snapshot(t, api, u.ID); after != before || n != count {
			t.Error("a rejected batch changed the stored data")
		}
	}

	withItems := func(ids ...string) apiclient.TransactBatchRequest {
		req := good
		req.Items = []apiclient.TransactBatchItem{} // [] on the wire, not null

		for _, p := range ids {
			req.Items = append(req.Items, apiclient.TransactBatchItem{ProductID: p})
		}

		return req
	}

	t.Run("B5 invalid cart", func(t *testing.T) {
		var seventeen []string
		for i := range 17 {
			seventeen = append(seventeen, fmt.Sprintf("P%03d", i+1))
		}

		cases := []struct {
			name   string
			req    apiclient.TransactBatchRequest
			detail string
		}{
			{"empty", withItems(), "items: the cart is empty"},
			{"17 items", withItems(seventeen...), fmt.Sprintf(`items: 17 items, profile %q allows at most 16`, profile)},
			{"duplicate", withItems("P001", "P002", "P001"), `items[2]: product "P001" is already in the cart`},
		}

		for _, c := range cases {
			_, err := api.TransactBatch(ctx, u.ID, c.req)

			var e *apiclient.Error
			if !shopclient.IsCode(err, 400, "invalid_cart") || !errors.As(err, &e) || e.Detail != c.detail {
				t.Errorf("%s: got %v, want 400 invalid_cart %q", c.name, err, c.detail)
			}
		}

		unchanged(t)
	})

	t.Run("B6 unknown product or discount", func(t *testing.T) {
		req := withItems("P001", "P099")
		if _, err := api.TransactBatch(ctx, u.ID, req); !shopclient.IsCode(err, 404, "product_not_found") || !strings.Contains(err.Error(), `items[1]: product "P099"`) {
			t.Errorf("unknown product: %v", err)
		}

		req = withItems("P001", "P002")
		half := "HALF"
		req.Items[0].DiscountCode = &half

		if _, err := api.TransactBatch(ctx, u.ID, req); !shopclient.IsCode(err, 404, "discount_not_found") || !strings.Contains(err.Error(), `items[0]: discount "HALF"`) {
			t.Errorf("unknown discount: %v", err)
		}

		if _, err := api.TransactBatch(ctx, "nobody", good); !shopclient.IsCode(err, 404, "account_not_found") {
			t.Errorf("unknown account: %v", err)
		}

		unchanged(t)
	})

	t.Run("B7 malformed requests", func(t *testing.T) {
		path := url + "/accounts/" + u.ID + "/transactions/batch"
		q, m := good.EncQuantities, good.EncMetadata
		cases := []struct{ name, body, detail string }{
			{"missing items", `{"enc_quantities":"` + q + `","enc_metadata":"` + m + `"}`, `missing field \"items\"`},
			{"null items", `{"items":null,"enc_quantities":"` + q + `","enc_metadata":"` + m + `"}`, `missing field \"items\"`},
			{"missing enc_quantities", `{"items":[{"product_id":"P001"}],"enc_metadata":"` + m + `"}`, `missing field \"enc_quantities\"`},
			{"missing enc_metadata", `{"items":[{"product_id":"P001"}],"enc_quantities":"` + q + `"}`, `missing field \"enc_metadata\"`},
			{"item without product_id", `{"items":[{"product_id":"P001"},{"discount_code":"COMBO"}],"enc_quantities":"` + q + `","enc_metadata":"` + m + `"}`, `missing field \"items[1].product_id\"`},
			{"unknown item field", `{"items":[{"product_id":"P001","quantity":2}],"enc_quantities":"` + q + `","enc_metadata":"` + m + `"}`, `unknown field \"quantity\"`},
			{"items not an array", `{"items":"P001","enc_quantities":"` + q + `","enc_metadata":"` + m + `"}`, `must be of type`},
			{"single-product body", `{"product_id":"P001","enc_quantity":"` + q + `","enc_metadata":"` + m + `"}`, `unknown field \"product_id\"`},
		}

		for _, c := range cases {
			status, body := post(t, path, "application/json", c.body)
			if status != 400 || !strings.Contains(body, `"error":"invalid_json"`) || !strings.Contains(body, c.detail) {
				t.Errorf("%s: got %d %s", c.name, status, body)
			}
		}

		unchanged(t)
	})

	t.Run("B8 unusable enc_quantities", func(t *testing.T) {
		low, err := u.Crypto.EncryptVectorAt([]float64{1, 1}, u.Keys.Profile().MaxLevel()-1)
		if err != nil {
			t.Fatal(err)
		}

		req := good
		req.EncQuantities, err = codec.CiphertextToB64(low)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := api.TransactBatch(ctx, u.ID, req); !shopclient.IsCode(err, 400, "context_mismatch") || !strings.Contains(err.Error(), "enc_quantities must be a fresh ciphertext") {
			t.Errorf("stale quantities: %v", err)
		}

		req = good
		req.EncQuantities = rawPrivateKey(t, u)

		if _, err := api.TransactBatch(ctx, u.ID, req); !shopclient.IsCode(err, 400, "secret_key_rejected") {
			t.Errorf("secret key as quantities: %v", err)
		}

		req = good
		req.EncMetadata = "@@@"

		if _, err := api.TransactBatch(ctx, u.ID, req); !shopclient.IsCode(err, 400, "invalid_payload") {
			t.Errorf("bad metadata: %v", err)
		}

		unchanged(t)
	})

	t.Run("B9 injected store failure", func(t *testing.T) {
		db, err := sql.Open("sqlite", "file:"+filepath.ToSlash(dbPath)+"?_pragma=busy_timeout(5000)")
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = db.Close() }()

		_, err = db.ExecContext(ctx, `CREATE TRIGGER inject_failure BEFORE INSERT ON transactions BEGIN SELECT RAISE(ABORT, 'injected'); END`)
		if err != nil {
			t.Fatal(err)
		}

		_, failed := api.TransactBatch(ctx, u.ID, good)

		_, err = db.ExecContext(ctx, `DROP TRIGGER inject_failure`)
		if err != nil {
			t.Fatal(err)
		}

		if !shopclient.IsCode(failed, 500, "internal_error") {
			t.Errorf("injected failure: %v", failed)
		}

		unchanged(t)

		if _, err := api.TransactBatch(ctx, u.ID, good); err != nil {
			t.Errorf("after removing the failure: %v", err)
		}
	})

	t.Run("B10 concurrent batches", func(t *testing.T) {
		v := account(t, api, id("b10"), profile, 100000)
		carts := [][]shopclient.CartItem{
			{{ProductID: "P001", Quantity: 2, DiscountCode: "COMBO"}, {ProductID: "P004", Quantity: 1}},
			{{ProductID: "P005", Quantity: 3, DiscountCode: "COMBO"}, {ProductID: "P002", Quantity: 1, DiscountCode: "DISC10"}},
		}

		var reqs []apiclient.TransactBatchRequest

		want := 100000.0

		for _, c := range carts {
			req, err := v.TransactBatchRequest(c)
			if err != nil {
				t.Fatal(err)
			}

			reqs = append(reqs, req)
			_, total := lines(c...)
			want -= total
		}

		var wg sync.WaitGroup

		for _, req := range reqs {
			wg.Add(1)

			go func() {
				defer wg.Done()

				if _, err := api.TransactBatch(ctx, v.ID, req); err != nil {
					t.Error(err)
				}
			}()
		}

		wg.Wait()

		if b, err := v.Balance(ctx); err != nil || !near(b, want) {
			t.Errorf("balance %.6f (%v), want %.2f: an update was lost", b, err, want)
		}
	})

	t.Run("B11 method not allowed", func(t *testing.T) {
		resp, err := http.Get(url + "/accounts/" + u.ID + "/transactions/batch") // #nosec G107 -- test server
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()

		if resp.StatusCode != http.StatusMethodNotAllowed {
			t.Errorf("GET: %d, want 405", resp.StatusCode)
		}
	})
}
