package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/filbertengyo/sisterpedia/internal/apiclient"
	"github.com/filbertengyo/sisterpedia/internal/bench"
	"github.com/filbertengyo/sisterpedia/internal/server/catalog"
	"github.com/filbertengyo/sisterpedia/internal/server/transact"
	"github.com/filbertengyo/sisterpedia/internal/serverproc"
	"github.com/filbertengyo/sisterpedia/internal/shopclient"
	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/monoclock"
)

const batchCartName = "K8"

const batchStartBalance = 400000.0

type batchLine struct {
	ProductID    string `json:"product_id"`
	Quantity     int    `json:"quantity"`
	DiscountCode string `json:"discount_code"`
}

type batchSetup struct {
	cart  []shopclient.CartItem
	terms []transact.BillTerms
	total float64
}

func loadBatchCart() (batchSetup, error) {
	repo, err := serverproc.RepoRoot()
	if err != nil {
		return batchSetup{}, err
	}
	b, err := os.ReadFile(filepath.Join(repo, "tests", "data", "functional.json")) // #nosec G304 -- fixed path inside the repository
	if err != nil {
		return batchSetup{}, err
	}
	var data struct {
		Carts []struct {
			Name  string      `json:"name"`
			Items []batchLine `json:"items"`
		} `json:"u14_carts"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		return batchSetup{}, err
	}
	cat, err := catalog.Load(filepath.Join(repo, "data", "catalog.json"))
	if err != nil {
		return batchSetup{}, err
	}
	for _, c := range data.Carts {
		if c.Name != batchCartName {
			continue
		}
		var s batchSetup
		for _, it := range c.Items {
			p, err := cat.Product(it.ProductID)
			if err != nil {
				return batchSetup{}, err
			}
			d, err := cat.Discount(it.DiscountCode)
			if err != nil {
				return batchSetup{}, err
			}
			t := transact.Terms(p, d)
			s.cart = append(s.cart, shopclient.CartItem{ProductID: it.ProductID, Quantity: it.Quantity, DiscountCode: it.DiscountCode})
			s.terms = append(s.terms, t)
			s.total += t.Price*float64(it.Quantity)*t.Factor - t.Fixed
		}
		return s, nil
	}
	return batchSetup{}, fmt.Errorf("cart %s not found in tests/data/functional.json", batchCartName)
}

// runBatch measures the batch comparison for one profile.
func runBatch(profile string, o options, raw string, api *apiclient.Client) error {
	setup, err := loadBatchCart()
	if err != nil {
		return err
	}
	log.Printf("[%s] batch: server evaluation (%d lines)", profile, len(setup.cart))
	galois, err := batchServer(profile, o, raw, setup)
	if err != nil {
		return err
	}
	if api == nil {
		return nil
	}
	log.Printf("[%s] batch: sizes and end-to-end", profile)
	return batchE2E(profile, o, raw, api.BaseURL, setup, galois)
}

// batchServer times the evaluation alone
func batchServer(profile string, o options, raw string, setup batchSetup) (int, error) {
	prof, err := ckks.GetProfile(profile)
	if err != nil {
		return 0, err
	}
	ks, err := prof.GenKeys()
	if err != nil {
		return 0, err
	}
	_, _, _, gks, err := ks.Parts()
	if err != nil {
		return 0, err
	}
	galois := 0
	for _, gk := range gks {
		galois += b64Size(len(gk))
	}
	cc, err := ks.NewClientCrypto()
	if err != nil {
		return 0, err
	}
	sc, err := ks.ExportPublic().NewServerCrypto()
	if err != nil {
		return 0, err
	}
	ev := sc.NewEvaluator()
	if err := batchServerRuns(profile, o, raw, setup, cc, sc, ev); err != nil {
		return 0, err
	}
	return galois, nil
}

func batchServerRuns(profile string, o options, raw string, setup batchSetup, cc ckks.ClientCrypto, sc ckks.ServerCrypto, ev ckks.Evaluator) error {
	var err error
	n := len(setup.cart)
	quantities := make([]float64, n)
	prices := make([]float64, n)
	factors := make([]float64, n)
	fixed := make([]float64, n)
	singles := make([]ckks.Ciphertext, n)
	for i, it := range setup.cart {
		quantities[i] = float64(it.Quantity)
		prices[i], factors[i], fixed[i] = setup.terms[i].Price, setup.terms[i].Factor, setup.terms[i].Fixed
		if singles[i], err = cc.EncryptScalar(quantities[i]); err != nil {
			return err
		}
	}
	cq, err := cc.EncryptVector(quantities)
	if err != nil {
		return err
	}
	balance, err := cc.EncryptScalar(batchStartBalance)
	if err != nil {
		return err
	}
	width := 1
	for width < n {
		width <<= 1
	}

	rec := &bench.Recorder{Profile: profile, Metric: "batch_server"}
	err = repeat(o, func(run int) error {
		step := func(name string) func() {
			t0 := monoclock.Now()
			return func() {
				if run > 0 {
					rec.Add(name, run, monoclock.Since(t0))
				}
			}
		}
		// the batch evaluation step by step (same calls as transact.TransactBatch)
		done := step("batch.encrypt_prices")
		cp, err := sc.EncryptVectorForMul(prices, cq.Level())
		if err != nil {
			return err
		}
		done()
		done = step("batch.mul_1")
		u, err := ev.MulFull(cq, cp)
		if err != nil {
			return err
		}
		done()
		done = step("batch.encrypt_discounts")
		cd, err := sc.EncryptVectorForMul(factors, u.Level())
		if err != nil {
			return err
		}
		done()
		done = step("batch.mul_2")
		v, err := ev.MulFull(u, cd)
		if err != nil {
			return err
		}
		done()
		done = step("batch.encrypt_fixed")
		ck, err := sc.EncryptVectorAt(fixed, v.Level())
		if err != nil {
			return err
		}
		done()
		done = step("batch.sub_fixed")
		lines, err := ev.SubFull(v, ck)
		if err != nil {
			return err
		}
		done()
		done = step(fmt.Sprintf("batch.inner_sum (%d slot)", width))
		total, err := ev.InnerSum(lines, width)
		if err != nil {
			return err
		}
		done()
		done = step("batch.sub_balance")
		if _, err := ev.SubFull(balance, total); err != nil {
			return err
		}
		done()

		start := monoclock.Now()
		res, err := transact.TransactBatch(sc, ev, balance, cq, setup.terms)
		if err != nil {
			return err
		}
		batchT := monoclock.Since(start)

		start = monoclock.Now()
		bal := balance
		for i := range setup.cart {
			r, err := transact.Transact(sc, ev, bal, singles[i], setup.terms[i])
			if err != nil {
				return err
			}
			bal = r.Balance
		}
		singleT := monoclock.Since(start)

		if run > 0 {
			rec.Add("batch.total", run, batchT)
			rec.Add(fmt.Sprintf("single.total (%dx Transact)", n), run, singleT)
		}
		// both must debit the same amount
		for _, ct := range []ckks.Ciphertext{res.Balance, bal} {
			got, err := cc.DecryptScalar(ct)
			if err != nil {
				return err
			}
			if want := batchStartBalance - setup.total; math.Abs(got-want) > 0.01 {
				return fmt.Errorf("server evaluation: balance %.6f, want %.2f", got, want)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	return bench.WriteSamples(raw, rec.Samples)
}

// exchangeLog sums the bytes of the HTTP exchanges seen by a client.
type exchangeLog struct {
	requests, reqBytes, respBytes int
}

func newCountingClient(baseURL string, log *exchangeLog) *apiclient.Client {
	c := apiclient.New(baseURL)
	c.OnExchange = func(_, _ string, req []byte, _ int, resp []byte) {
		log.requests++
		log.reqBytes += len(req)
		log.respBytes += len(resp)
	}
	return c
}

// newBatchUser activates a fresh account, loads the catalog and tops up the
// starting balance (none of this is timed).
func newBatchUser(api *apiclient.Client, profile, tag string, i int) (*shopclient.User, error) {
	ctx := context.Background()
	u, err := shopclient.New(api, fmt.Sprintf("bb-%s-%s-%d-%d", profile, tag, i, time.Now().UnixNano()%1_000_000), profile)
	if err != nil {
		return nil, err
	}
	if _, err := u.Activate(ctx); err != nil {
		return nil, err
	}
	if err := u.LoadCatalog(ctx); err != nil {
		return nil, err
	}
	if _, err := u.Topup(ctx, batchStartBalance); err != nil {
		return nil, err
	}
	return u, nil
}

func checkBalance(what string, got, want float64) error {
	if math.Abs(got-want) > 0.01 {
		return fmt.Errorf("%s: balance %.6f, want %.2f", what, got, want)
	}
	return nil
}

// batchE2E measures one cart over HTTP against the real server: the bytes on
// the wire and stored in the history once, then the timed runs.
func batchE2E(profile string, o options, raw, baseURL string, setup batchSetup, galois int) error {
	ctx := context.Background()
	n := len(setup.cart)
	want := batchStartBalance - setup.total

	// sizes: one cart each way, counted from the real request and response bodies
	var batchLog, singleLog, histBatch, histSingle exchangeLog
	bu, err := newBatchUser(apiclient.New(baseURL), profile, "size-b", 0)
	if err != nil {
		return err
	}
	bu.API = newCountingClient(baseURL, &batchLog)
	res, err := bu.TransactBatch(ctx, setup.cart)
	if err != nil {
		return err
	}
	if err := checkBalance("batch size run", res.Balance, want); err != nil {
		return err
	}
	bu.API = newCountingClient(baseURL, &histBatch)
	if _, err := bu.History(ctx); err != nil {
		return err
	}

	su, err := newBatchUser(apiclient.New(baseURL), profile, "size-s", 0)
	if err != nil {
		return err
	}
	su.API = newCountingClient(baseURL, &singleLog)
	var last shopclient.TransactResult
	for _, it := range setup.cart {
		if last, err = su.Transact(ctx, it.ProductID, it.Quantity, it.DiscountCode); err != nil {
			return err
		}
	}
	if err := checkBalance("single size run", last.Balance, want); err != nil {
		return err
	}
	su.API = newCountingClient(baseURL, &histSingle)
	if _, err := su.History(ctx); err != nil {
		return err
	}

	row := func(name string, v int) bench.SizeRow {
		return bench.SizeRow{Profile: profile, Artifact: name, Binary: v, Base64: v}
	}
	if err := bench.WriteSizesFile(raw, profile+"_batch_sizes.csv", []bench.SizeRow{
		row("batch: cart lines", n),
		row("batch: galois_keys bytes (Activate, once)", galois),
		row("batch: requests", batchLog.requests),
		row("batch: request bytes", batchLog.reqBytes),
		row("batch: response bytes", batchLog.respBytes),
		row("batch: history bytes", histBatch.respBytes),
		row("single: requests", singleLog.requests),
		row("single: request bytes", singleLog.reqBytes),
		row("single: response bytes", singleLog.respBytes),
		row("single: history bytes", histSingle.respBytes),
	}); err != nil {
		return err
	}

	// timed runs
	api := apiclient.New(baseURL)
	single, err := newBatchUser(api, profile, "s", 0)
	if err != nil {
		return err
	}
	rec := &bench.Recorder{Profile: profile, Metric: "batch_e2e"}
	restore := false // the single account starts topped up
	err = repeat(o, func(run int) error {
		// batch: a fresh account per run (see the comment on batchCartName)
		u, err := newBatchUser(api, profile, "b", run)
		if err != nil {
			return err
		}
		start := monoclock.Now()
		r, err := u.TransactBatch(ctx, setup.cart)
		d := monoclock.Since(start)
		if err != nil {
			return err
		}
		if err := checkBalance("batch run", r.Balance, want); err != nil {
			return err
		}
		if run > 0 {
			rec.Add("batch", run, d)
			rec.Add("batch.client_encrypt", run, u.Last.Encrypt)
			rec.Add("batch.client_decrypt", run, u.Last.Decrypt)
		}

		// the same lines one request each; the balance is restored first (untimed)
		if restore {
			if _, err := single.Topup(ctx, setup.total); err != nil {
				return err
			}
		}
		restore = true
		var enc, dec time.Duration
		start = monoclock.Now()
		var last shopclient.TransactResult
		for _, it := range setup.cart {
			if last, err = single.Transact(ctx, it.ProductID, it.Quantity, it.DiscountCode); err != nil {
				return err
			}
			enc += single.Last.Encrypt
			dec += single.Last.Decrypt
		}
		d = monoclock.Since(start)
		if err := checkBalance("single run", last.Balance, want); err != nil {
			return err
		}
		if run > 0 {
			label := fmt.Sprintf("single (%dx)", n)
			rec.Add(label, run, d)
			rec.Add(label+".client_encrypt", run, enc)
			rec.Add(label+".client_decrypt", run, dec)
		}
		return nil
	})
	if err != nil {
		return err
	}
	return bench.WriteSamples(raw, rec.Samples)
}
