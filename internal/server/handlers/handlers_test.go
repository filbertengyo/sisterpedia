package handlers_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"io"
	"log"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/filbertengyo/sisterpedia/internal/apiclient"
	"github.com/filbertengyo/sisterpedia/internal/server/catalog"
	"github.com/filbertengyo/sisterpedia/internal/server/handlers"
	"github.com/filbertengyo/sisterpedia/internal/server/service"
	"github.com/filbertengyo/sisterpedia/internal/server/store"
	"github.com/filbertengyo/sisterpedia/internal/shopclient"
	"github.com/filbertengyo/sisterpedia/pkg/ckks"
)

const origin = "http://localhost:3000"

// maxBodyBytes matches the server default (internal/server/config).
const maxBodyBytes = 48 << 20

func newServer(t *testing.T) *httptest.Server {
	t.Helper()
	return newServerAt(t, filepath.Join(t.TempDir(), "shop.db"))
}

// newServerAt starts the API on the database at dbPath.
func newServerAt(t *testing.T, dbPath string) *httptest.Server {
	t.Helper()
	st, err := store.Open(dbPath)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	cat, err := catalog.Load("../../../data/catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	svc := service.New(ckks.Profiles(), st, cat, maxBodyBytes)
	h := handlers.New(svc, handlers.Options{AllowedOrigins: []string{origin}, MaxBodyBytes: maxBodyBytes, Logger: log.New(io.Discard, "", 0)})
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

func near(a, b float64) bool { return math.Abs(a-b) <= 1e-2 }

func TestFullFlow(t *testing.T) {
	srv := newServer(t)
	ctx := context.Background()
	api := apiclient.New(srv.URL)
	u, err := shopclient.New(api, "alice", "p1")
	if err != nil {
		t.Fatal(err)
	}
	b0, err := u.Activate(ctx)
	if err != nil || !near(b0, 0) {
		t.Fatalf("activate: %v %v", b0, err)
	}
	if _, err := u.Activate(ctx); !shopclient.IsCode(err, 409, "account_exists") {
		t.Fatalf("double activation: %v", err)
	}
	if b, err := u.Topup(ctx, 100000); err != nil || !near(b, 100000) {
		t.Fatalf("topup: %v %v", b, err)
	}
	r, err := u.Transact(ctx, "P001", 2, "COMBO")
	if err != nil || !near(r.Total, 22000) || !near(r.Balance, 78000) {
		t.Fatalf("transact: %+v %v", r, err)
	}
	h, err := u.History(ctx)
	if err != nil || len(h) != 1 || len(h[0].Items) != 1 || h[0].Items[0] != (shopclient.HistoryItem{ProductID: "P001", Quantity: 2, DiscountCode: "COMBO"}) || !near(h[0].Total, 22000) {
		t.Fatalf("history: %+v %v", h, err)
	}
	if b, err := u.Balance(ctx); err != nil || !near(b, 78000) {
		t.Fatalf("balance: %v %v", b, err)
	}
}

func post(t *testing.T, url, ctype, body string) (int, string) {
	t.Helper()
	resp, err := http.Post(url, ctype, strings.NewReader(body)) // #nosec G107 -- test server
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	b, _ := io.ReadAll(resp.Body)
	return resp.StatusCode, string(b)
}

func TestRejectionsLeaveDataUnchanged(t *testing.T) {
	srv := newServer(t)
	ctx := context.Background()
	api := apiclient.New(srv.URL)
	u, _ := shopclient.New(api, "bob", "p1")
	if _, err := u.Activate(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := u.Topup(ctx, 5000); err != nil {
		t.Fatal(err)
	}
	before, _ := api.Balance(ctx, "bob")

	enc, _ := u.EncryptB64(1)
	cases := []struct {
		name, path, ctype, body string
		status                  int
		code                    string
	}{
		{"malformed json", "/accounts/bob/topup", "application/json", `{"enc_amount":`, 400, "invalid_json"},
		{"wrong type", "/accounts/bob/topup", "application/json", `{"enc_amount": 123}`, 400, "invalid_json"},
		{"unknown field", "/accounts/bob/topup", "application/json", `{"enc_amount":"` + enc + `","amount":1}`, 400, "invalid_json"},
		{"missing field", "/accounts/bob/topup", "application/json", `{}`, 400, "invalid_json"},
		{"trailing data", "/accounts/bob/topup", "application/json", `{"enc_amount":"` + enc + `"}{}`, 400, "invalid_json"},
		{"wrong content type", "/accounts/bob/topup", "text/plain", `{"enc_amount":"` + enc + `"}`, 400, "invalid_json"},
		{"empty base64", "/accounts/bob/topup", "application/json", `{"enc_amount":""}`, 400, "invalid_payload"},
		{"invalid base64", "/accounts/bob/topup", "application/json", `{"enc_amount":"@@@"}`, 400, "invalid_payload"},
		{"unloadable binary", "/accounts/bob/topup", "application/json", `{"enc_amount":"` + base64.StdEncoding.EncodeToString([]byte("not a ciphertext")) + `"}`, 400, "invalid_payload"},
		{"unknown product", "/accounts/bob/transactions", "application/json", `{"product_id":"NOPE","enc_quantity":"` + enc + `","enc_metadata":"` + enc + `"}`, 404, "product_not_found"},
		{"unknown discount", "/accounts/bob/transactions", "application/json", `{"product_id":"P001","discount_code":"NOPE","enc_quantity":"` + enc + `","enc_metadata":"` + enc + `"}`, 404, "discount_not_found"},
		{"unknown account", "/accounts/nobody/topup", "application/json", `{"enc_amount":"` + enc + `"}`, 404, "account_not_found"},
		{"bad user id", "/accounts/UPPER/topup", "application/json", `{"enc_amount":"` + enc + `"}`, 400, "invalid_json"},
	}
	for _, c := range cases {
		status, body := post(t, srv.URL+c.path, c.ctype, c.body)
		if status != c.status || !strings.Contains(body, `"error":"`+c.code+`"`) {
			t.Errorf("%s: got %d %s, want %d %s", c.name, status, body, c.status, c.code)
		}
	}
	after, _ := api.Balance(ctx, "bob")
	if after.EncBalance != before.EncBalance {
		t.Fatal("balance changed after rejected requests")
	}
	h, _ := api.History(ctx, "bob")
	if len(h.Transactions) != 0 {
		t.Fatal("history changed after rejected requests")
	}
}

// rawPrivateKey returns the raw serialization of the user's secret key, as a
// misbehaving client would put it into a public field.
func rawPrivateKey(t *testing.T, u *shopclient.User) string {
	t.Helper()
	raw, err := u.Keys.MarshalJSON()
	if err != nil {
		t.Fatal(err)
	}
	var parts struct {
		SK []byte `json:"sk"`
	}
	if err := json.Unmarshal(raw, &parts); err != nil || len(parts.SK) == 0 {
		t.Fatalf("cannot extract the secret key blob: %v", err)
	}
	return base64.StdEncoding.EncodeToString(parts.SK)
}

func TestActivateRejectsPrivateKeyAndForeignProfile(t *testing.T) {
	srv := newServer(t)
	ctx := context.Background()
	api := apiclient.New(srv.URL)
	u, _ := shopclient.New(api, "carol", "p1")
	req, _ := u.ActivateRequest()
	sk := rawPrivateKey(t, u)

	withSK := req
	withSK.PublicKey = sk
	if _, err := api.Activate(ctx, withSK); !shopclient.IsCode(err, 400, "secret_key_rejected") {
		t.Errorf("sk as public_key: %v", err)
	}
	withSK = req
	withSK.RelinKey = sk
	if _, err := api.Activate(ctx, withSK); !shopclient.IsCode(err, 400, "secret_key_rejected") {
		t.Errorf("sk as relin_key: %v", err)
	}
	withSK = req
	withSK.GaloisKeys = append([]string{sk}, req.GaloisKeys[1:]...)
	if _, err := api.Activate(ctx, withSK); !shopclient.IsCode(err, 400, "secret_key_rejected") {
		t.Errorf("sk as galois key: %v", err)
	}
	bad := req
	bad.Profile = "p9"
	if _, err := api.Activate(ctx, bad); !shopclient.IsCode(err, 400, "context_mismatch") {
		t.Errorf("foreign profile: %v", err)
	}
	// p2 keys with the p1 profile
	u2, _ := shopclient.New(api, "carol", "p2")
	req2, _ := u2.ActivateRequest()
	mixed := req
	mixed.PublicKey = req2.PublicKey
	if _, err := api.Activate(ctx, mixed); !shopclient.IsCode(err, 400, "invalid_payload") {
		t.Errorf("p2 public key with the p1 profile: %v", err)
	}
	// ciphertext of another profile
	mixed = req
	mixed.EncBalance = req2.EncBalance
	if _, err := api.Activate(ctx, mixed); !shopclient.IsCode(err, 400, "context_mismatch") {
		t.Errorf("p2 balance with the p1 profile: %v", err)
	}
	if _, err := api.Balance(ctx, "carol"); !shopclient.IsCode(err, 404, "account_not_found") {
		t.Errorf("rejected activation must not create the account: %v", err)
	}
	// unknown JSON field in Activate (e.g. a secret_key field) is rejected
	status, body := post(t, srv.URL+"/accounts", "application/json", `{"user_id":"carol","secret_key":"AAAA"}`)
	if status != 400 || !strings.Contains(body, "invalid_json") {
		t.Errorf("secret_key field: %d %s", status, body)
	}
}

func TestActivateRejectsBadGaloisKeys(t *testing.T) {
	srv := newServer(t)
	ctx := context.Background()
	api := apiclient.New(srv.URL)
	u, _ := shopclient.New(api, "dave", "p1")
	req, err := u.ActivateRequest()
	if err != nil {
		t.Fatal(err)
	}
	if len(req.GaloisKeys) != 4 {
		t.Fatalf("activate request carries %d galois keys, want 4", len(req.GaloisKeys))
	}

	missing := req
	missing.GaloisKeys = nil
	if _, err := api.Activate(ctx, missing); !shopclient.IsCode(err, 400, "invalid_json") {
		t.Errorf("missing galois_keys: %v", err)
	}

	swapped := req
	swapped.GaloisKeys = append([]string{}, req.GaloisKeys...)
	swapped.GaloisKeys[0], swapped.GaloisKeys[1] = swapped.GaloisKeys[1], swapped.GaloisKeys[0]

	u2, _ := shopclient.New(api, "dave", "p2")
	req2, err := u2.ActivateRequest()
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name string
		gks  []string
	}{
		{"empty list", []string{}},
		{"one short", req.GaloisKeys[:3]},
		{"one extra", append(append([]string{}, req.GaloisKeys...), req.GaloisKeys[0])},
		{"out of order", swapped.GaloisKeys},
		{"empty string", append([]string{""}, req.GaloisKeys[1:]...)},
		{"invalid base64", append([]string{"not base64!"}, req.GaloisKeys[1:]...)},
		{"relinearization key", append([]string{req.RelinKey}, req.GaloisKeys[1:]...)},
		{"p2 galois key", append([]string{req2.GaloisKeys[0]}, req.GaloisKeys[1:]...)},
	}
	for _, c := range cases {
		bad := req
		bad.GaloisKeys = c.gks
		if _, err := api.Activate(ctx, bad); !shopclient.IsCode(err, 400, "invalid_payload") {
			t.Errorf("%s: %v", c.name, err)
		}
	}
	if _, err := api.Balance(ctx, "dave"); !shopclient.IsCode(err, 404, "account_not_found") {
		t.Errorf("rejected activation must not create the account: %v", err)
	}

	if _, err := api.Activate(ctx, req); err != nil {
		t.Fatalf("valid activation: %v", err)
	}
	if b, err := u.Topup(ctx, 1000); err != nil || !near(b, 1000) {
		t.Fatalf("topup after activation: %v %v", b, err)
	}
}

func TestActivateP2FitsBodyLimit(t *testing.T) {
	srv := newServer(t)
	ctx := context.Background()
	api := apiclient.New(srv.URL)
	u, err := shopclient.New(api, "erin", "p2")
	if err != nil {
		t.Fatal(err)
	}
	req, err := u.ActivateRequest()
	if err != nil {
		t.Fatal(err)
	}
	body, err := json.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	if len(body) <= 16<<20 || len(body) > maxBodyBytes {
		t.Fatalf("p2 activate body is %d bytes, expected between 16 MiB and %d", len(body), maxBodyBytes)
	}
	if _, err := api.Activate(ctx, req); err != nil {
		t.Fatalf("p2 activation: %v", err)
	}
	if b, err := u.Topup(ctx, 5000); err != nil || !near(b, 5000) {
		t.Fatalf("p2 topup: %v %v", b, err)
	}
}

func TestConcurrentTopups(t *testing.T) {
	srv := newServer(t)
	ctx := context.Background()
	api := apiclient.New(srv.URL)
	u, _ := shopclient.New(api, "dave", "p1")
	if _, err := u.Activate(ctx); err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	const n = 8
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			enc, _ := u.EncryptB64(100)
			if _, err := api.Topup(ctx, "dave", enc); err != nil {
				t.Error(err)
			}
		}()
	}
	wg.Wait()
	if b, err := u.Balance(ctx); err != nil || !near(b, n*100) {
		t.Fatalf("balance after %d concurrent topups = %v (%v)", n, b, err)
	}
}

func TestCORS(t *testing.T) {
	srv := newServer(t)
	for _, tc := range []struct {
		origin string
		allow  bool
	}{{origin, true}, {"http://evil.example", false}} {
		req, _ := http.NewRequest(http.MethodOptions, srv.URL+"/accounts", nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Access-Control-Request-Method", "POST")
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		_ = resp.Body.Close()
		got := resp.Header.Get("Access-Control-Allow-Origin")
		if tc.allow && (got != origin || resp.StatusCode != http.StatusNoContent) {
			t.Errorf("allowed origin: status %d header %q", resp.StatusCode, got)
		}
		if !tc.allow && got != "" {
			t.Errorf("foreign origin got CORS header %q", got)
		}
	}
}
