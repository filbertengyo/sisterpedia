// Command bench measures the metrics of Table 2.7 of the assignment for each
// CKKS profile with the same inputs and operation sequence: key generation,
// client-side crypto, server-side evaluation (no network, no DB), end-to-end
// Topup/Transact over HTTP against the real server binary, and serialized
// artifact sizes (binary vs Base64). Each metric uses 5 warm-up runs and 30
// measured runs with a monotonic clock; raw data goes to bench/results/raw.
//
//	go run ./cmd/bench                 # both profiles, then the summary
//	go run ./cmd/bench -report         # only regenerate summary.md/ENVIRONMENT.md
//	go run ./cmd/bench -batch-only     # only the batch (SIMD) vs single comparison (batch.go)
//	node bench/wasm/bench.mjs          # WASM client metrics (uses fixtures written here)
package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/base64"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/filbertengyo/sisterpedia/internal/apiclient"
	"github.com/filbertengyo/sisterpedia/internal/bench"
	"github.com/filbertengyo/sisterpedia/internal/server/catalog"
	"github.com/filbertengyo/sisterpedia/internal/server/transact"
	"github.com/filbertengyo/sisterpedia/internal/serverproc"
	"github.com/filbertengyo/sisterpedia/internal/shopclient"
	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/filbertengyo/sisterpedia/pkg/monoclock"
	"github.com/tuneinsight/lattigo/v6/core/rlwe"
	lckks "github.com/tuneinsight/lattigo/v6/schemes/ckks"
)

type options struct {
	profiles []string
	warmup   int
	runs     int
	out      string
	server   string
	skipE2E  bool
	fixtures string
}

// Same inputs for every profile.
const (
	topupAmount = 100000.0
	quantity    = 2.0
)

var (
	metadata = []float64{1, 2, 3} // [P001, qty 2, COMBO]
	product  = catalog.Product{ProductID: "P001", NumericID: 1, BasePrice: 12500}
	discount = catalog.Discount{Code: "COMBO", NumericID: 3, Percent: 0.1, Fixed: 500}
)

func main() {
	var o options
	profile := flag.String("profile", "all", "profile to measure: p1, p2 or all")
	flag.IntVar(&o.warmup, "warmup", 5, "warm-up runs (not recorded)")
	flag.IntVar(&o.runs, "runs", 30, "measured runs")
	flag.StringVar(&o.out, "out", "bench/results", "results directory (raw CSVs in <out>/raw)")
	flag.StringVar(&o.server, "server", "", "base URL of a running server for e2e (default: build and start cmd/server)")
	flag.BoolVar(&o.skipE2E, "skip-e2e", false, "skip the end-to-end metric")
	flag.StringVar(&o.fixtures, "fixtures", filepath.Join(os.TempDir(), "sisterpedia-bench"), "directory for WASM benchmark fixtures (TEST ONLY keys)")
	reportOnly := flag.Bool("report", false, "only regenerate the summary from raw data")
	batchOnly := flag.Bool("batch-only", false, "only run the batch (SIMD) vs single comparison, keep the other raw data")
	flag.Parse()

	benchDir := filepath.Dir(filepath.Clean(o.out))
	if *reportOnly {
		if err := bench.WriteReport(o.out, benchDir); err != nil {
			log.Fatal(err)
		}
		log.Printf("wrote %s and %s", filepath.Join(o.out, "summary.md"), filepath.Join(benchDir, "ENVIRONMENT.md"))
		return
	}

	o.profiles = nil
	for _, p := range ckks.Profiles() {
		o.profiles = append(o.profiles, p.Name())
	}
	if *profile != "all" {
		o.profiles = strings.Split(*profile, ",")
	}
	raw := filepath.Join(o.out, "raw")
	if err := os.MkdirAll(raw, 0o750); err != nil {
		log.Fatal(err)
	}
	env := bench.CaptureEnvironment()
	envFiles := []string{"environment_batch.json"}
	if !*batchOnly {
		envFiles = append(envFiles, "environment_native.json")
	}
	for _, f := range envFiles {
		if err := bench.WriteJSON(filepath.Join(raw, f), env); err != nil {
			log.Fatal(err)
		}
	}
	log.Printf("environment: %s, %d cores, %s, %s", env.CPU, env.Cores, env.OSVersion, env.GoVersion)

	var api *apiclient.Client
	if !o.skipE2E {
		url := o.server
		if url == "" {
			srv, stop, err := startServer()
			if err != nil {
				log.Fatal(err)
			}
			defer stop()
			url = srv.URL
		}
		api = apiclient.New(url)
	}

	for _, p := range o.profiles {
		if !*batchOnly {
			if err := runProfile(p, o, raw, api); err != nil {
				log.Fatalf("%s: %v", p, err)
			}
		}
		if err := runBatch(p, o, raw, api); err != nil {
			log.Fatalf("%s batch: %v", p, err)
		}
	}
	if !*batchOnly {
		if err := wasmSizes(raw); err != nil {
			log.Printf("wasm size: %v (run `make wasm` first)", err)
		}
	}
	if err := bench.WriteReport(o.out, benchDir); err != nil {
		log.Fatal(err)
	}
	log.Printf("done: %s", filepath.Join(o.out, "summary.md"))
}

func startServer() (*serverproc.Server, func(), error) {
	repo, err := serverproc.RepoRoot()
	if err != nil {
		return nil, nil, err
	}
	tmp, err := os.MkdirTemp("", "sisterpedia-bench-")
	if err != nil {
		return nil, nil, err
	}
	bin, err := serverproc.Build(repo, tmp)
	if err != nil {
		return nil, nil, err
	}
	srv, err := serverproc.New(repo, bin, tmp)
	if err != nil {
		return nil, nil, err
	}
	if err := srv.Start(); err != nil {
		return nil, nil, err
	}
	log.Printf("server process started at %s (pid %d)", srv.URL, srv.PID())
	return srv, func() { _ = srv.Stop(); _ = os.RemoveAll(tmp) }, nil
}

// repeat runs f warmup+runs times and records only the measured runs.
func repeat(o options, f func(run int) error) error {
	for i := 0; i < o.warmup; i++ {
		if err := f(0); err != nil {
			return err
		}
	}
	for i := 1; i <= o.runs; i++ {
		if err := f(i); err != nil {
			return err
		}
	}
	return nil
}

func runProfile(profile string, o options, raw string, api *apiclient.Client) error {
	prof, err := ckks.GetProfile(profile)
	if err != nil {
		return err
	}
	log.Printf("[%s] keygen", profile)

	// 1. key generation (client), separate from the services. These are the
	// same Lattigo calls Profile.GenKeys makes, timed one by one.
	kg := &bench.Recorder{Profile: profile, Metric: "keygen"}
	if err := repeat(o, func(run int) error {
		t, err := timedKeygen(prof)
		if run > 0 {
			kg.Add("params", run, t.params)
			kg.Add("sk", run, t.sk)
			kg.Add("pk", run, t.pk)
			kg.Add("rlk", run, t.rlk)
			kg.Add("total", run, t.params+t.sk+t.pk+t.rlk)
		}
		return err
	}); err != nil {
		return err
	}
	if err := bench.WriteSamples(raw, kg.Samples); err != nil {
		return err
	}

	ks, err := prof.GenKeys()
	if err != nil {
		return err
	}
	cc, err := ks.NewClientCrypto()
	if err != nil {
		return err
	}
	sc, err := ks.ExportPublic().NewServerCrypto()
	if err != nil {
		return err
	}
	ev := sc.NewEvaluator()
	lib, err := newLibCrypto(prof, ks)
	if err != nil {
		return err
	}
	terms := transact.Terms(product, discount)

	// realistic inputs: balance after one transaction (level L-2), its total
	bal0, err := cc.EncryptScalar(0)
	if err != nil {
		return err
	}
	amt, err := cc.EncryptScalar(topupAmount)
	if err != nil {
		return err
	}
	bal1, err := transact.Topup(ev, bal0, amt)
	if err != nil {
		return err
	}
	cq, err := cc.EncryptScalar(quantity)
	if err != nil {
		return err
	}
	res, err := transact.Transact(sc, ev, bal1, cq, terms)
	if err != nil {
		return err
	}
	cmeta, err := cc.EncryptVector(metadata)
	if err != nil {
		return err
	}

	// 2. client crypto, no network
	log.Printf("[%s] client crypto", profile)
	cr := &bench.Recorder{Profile: profile, Metric: "client"}
	enc := func(name string, values []float64, run int) error {
		t0 := monoclock.Now()
		pt, err := lib.encode(values)
		if err != nil {
			return err
		}
		t1 := monoclock.Now()
		if _, err := lib.encrypt(pt); err != nil {
			return err
		}
		t2 := monoclock.Now()
		if run > 0 {
			cr.Add("encode "+name, run, monoclock.Between(t0, t1))
			cr.Add("encrypt "+name, run, monoclock.Between(t1, t2))
			cr.Add("encode+encrypt "+name, run, monoclock.Between(t0, t2))
		}
		return nil
	}
	dec := func(name string, ct ckks.Ciphertext, n, run int) error {
		raw, err := lib.rawCiphertext(ct)
		if err != nil {
			return err
		}
		t0 := monoclock.Now()
		pt := lib.decrypt(raw)
		t1 := monoclock.Now()
		if _, err := lib.decode(pt, n); err != nil {
			return err
		}
		t2 := monoclock.Now()
		if run > 0 {
			cr.Add("decrypt "+name, run, monoclock.Between(t0, t1))
			cr.Add("decode "+name, run, monoclock.Between(t1, t2))
			cr.Add("decrypt+decode "+name, run, monoclock.Between(t0, t2))
		}
		return nil
	}
	if err := repeat(o, func(run int) error {
		if err := enc("amount", []float64{topupAmount}, run); err != nil {
			return err
		}
		if err := enc("quantity", []float64{quantity}, run); err != nil {
			return err
		}
		if err := enc("metadata", metadata, run); err != nil {
			return err
		}
		if err := dec("balance", res.Balance, 1, run); err != nil {
			return err
		}
		if err := dec("total", res.Total, 1, run); err != nil {
			return err
		}
		return dec("metadata", cmeta, 3, run)
	}); err != nil {
		return err
	}
	if err := bench.WriteSamples(raw, cr.Samples); err != nil {
		return err
	}

	// 3. server evaluation, same operations as the server, no network/DB.
	// Every Mul* call includes relinearization and rescaling, and every
	// Add*/Sub* call includes the level alignment, exactly as in the server.
	log.Printf("[%s] server evaluation", profile)
	sv := &bench.Recorder{Profile: profile, Metric: "server"}
	if err := repeat(o, func(run int) error {
		start := monoclock.Now()
		if _, err := transact.Topup(ev, res.Balance, amt); err != nil {
			return err
		}
		totalT := monoclock.Since(start)

		step := func(name string) func() {
			t0 := monoclock.Now()
			return func() {
				if run > 0 {
					sv.Add(name, run, monoclock.Since(t0))
				}
			}
		}
		done := step("encrypt_price")
		cp, err := sc.EncryptScalarForMul(terms.Price, cq.Level())
		if err != nil {
			return err
		}
		done()
		done = step("mul_1")
		u, err := ev.MulFull(cq, cp)
		if err != nil {
			return err
		}
		done()
		done = step("encrypt_discount")
		cd, err := sc.EncryptScalarForMul(terms.Factor, u.Level())
		if err != nil {
			return err
		}
		done()
		done = step("mul_2")
		v, err := ev.MulFull(u, cd)
		if err != nil {
			return err
		}
		done()
		done = step("encrypt_fixed")
		ck, err := sc.EncryptScalarAt(terms.Fixed, v.Level())
		if err != nil {
			return err
		}
		done()
		done = step("sub_fixed")
		t, err := ev.SubFull(v, ck)
		if err != nil {
			return err
		}
		done()
		done = step("sub_balance")
		if _, err := ev.SubFull(res.Balance, t); err != nil {
			return err
		}
		done()

		start = monoclock.Now()
		if _, err := transact.Transact(sc, ev, res.Balance, cq, terms); err != nil {
			return err
		}
		totalX := monoclock.Since(start)
		if run > 0 {
			sv.Add("topup.total", run, totalT)
			sv.Add("transact.total", run, totalX)
		}
		return nil
	}); err != nil {
		return err
	}
	if err := bench.WriteSamples(raw, sv.Samples); err != nil {
		return err
	}

	// 4. sizes of serialized artifacts
	if err := sizes(raw, profile, ks, cc, res, cmeta, amt, cq); err != nil {
		return err
	}

	// fixtures for the WASM benchmark (TEST ONLY keys, written to a temp dir)
	if err := writeFixtures(o.fixtures, profile, ks, res, cmeta); err != nil {
		log.Printf("fixtures: %v", err)
	}

	// 5. end-to-end over HTTP + SQLite
	if api != nil {
		log.Printf("[%s] end-to-end", profile)
		if err := e2e(api, profile, o, raw); err != nil {
			return err
		}
	}
	return nil
}

// keygenTimes are the durations of the four key generation stages.
type keygenTimes struct{ params, sk, pk, rlk time.Duration }

// timedKeygen performs the same Lattigo calls as ckks.Profile.GenKeys and
// times each stage.
func timedKeygen(p ckks.Profile) (keygenTimes, error) {
	var t keygenTimes

	t0 := monoclock.Now()
	params, err := newParams(p)
	if err != nil {
		return t, err
	}
	t1 := monoclock.Now()
	kgen := lckks.NewKeyGenerator(params)
	sk := kgen.GenSecretKeyNew()
	t2 := monoclock.Now()
	pk := kgen.GenPublicKeyNew(sk)
	t3 := monoclock.Now()
	_ = kgen.GenRelinearizationKeyNew(sk)
	t4 := monoclock.Now()

	t.params, t.sk, t.pk, t.rlk = monoclock.Between(t0, t1), monoclock.Between(t1, t2), monoclock.Between(t2, t3), monoclock.Between(t3, t4)
	_ = pk

	return t, nil
}

func newParams(p ckks.Profile) (lckks.Parameters, error) {
	return lckks.NewParametersFromLiteral(lckks.ParametersLiteral{
		LogN: p.LogN(), LogQ: p.LogQ(), LogP: p.LogP(), LogDefaultScale: p.LogDefaultScale(),
	})
}

// libCrypto exposes the encode / encrypt / decrypt / decode stages that
// ckks.ClientCrypto performs in one call, so they can be timed separately.
type libCrypto struct {
	params    lckks.Parameters
	encoder   *lckks.Encoder
	encryptor *rlwe.Encryptor
	decryptor *rlwe.Decryptor
}

func newLibCrypto(p ckks.Profile, ks ckks.Keyset) (*libCrypto, error) {
	params, err := newParams(p)
	if err != nil {
		return nil, err
	}
	skBin, pkBin, _, _, err := ks.Parts()
	if err != nil {
		return nil, err
	}
	var sk rlwe.SecretKey
	if err := sk.UnmarshalBinary(skBin); err != nil {
		return nil, err
	}
	var pk rlwe.PublicKey
	if err := pk.UnmarshalBinary(pkBin); err != nil {
		return nil, err
	}
	return &libCrypto{
		params: params, encoder: lckks.NewEncoder(params),
		encryptor: lckks.NewEncryptor(params, &pk), decryptor: lckks.NewDecryptor(params, &sk),
	}, nil
}

func (l *libCrypto) encode(values []float64) (*rlwe.Plaintext, error) {
	pt := lckks.NewPlaintext(l.params, l.params.MaxLevel())
	return pt, l.encoder.Encode(values, pt)
}

func (l *libCrypto) encrypt(pt *rlwe.Plaintext) (*rlwe.Ciphertext, error) {
	return l.encryptor.EncryptNew(pt)
}

func (l *libCrypto) decrypt(ct *rlwe.Ciphertext) *rlwe.Plaintext { return l.decryptor.DecryptNew(ct) }

func (l *libCrypto) decode(pt *rlwe.Plaintext, n int) ([]float64, error) {
	out := make([]float64, n)
	return out, l.encoder.Decode(pt, out)
}

// rawCiphertext extracts the library ciphertext from the envelope.
func (l *libCrypto) rawCiphertext(ct ckks.Ciphertext) (*rlwe.Ciphertext, error) {
	doc, err := ct.MarshalJSON()
	if err != nil {
		return nil, err
	}
	var env struct {
		Ciphertext []byte `json:"ciphertext"`
	}
	if err := json.Unmarshal(doc, &env); err != nil {
		return nil, err
	}
	out := new(rlwe.Ciphertext)
	return out, out.UnmarshalBinary(env.Ciphertext)
}

func b64Size(n int) int { return base64.StdEncoding.EncodedLen(n) }

func sizes(raw, profile string, ks ckks.Keyset, cc ckks.ClientCrypto, res transact.Result, cmeta, amt, cq ckks.Ciphertext) error {
	skBin, pkBin, rlkBin, gkBins, err := ks.Parts()
	if err != nil {
		return err
	}
	gkSize, gkB64Size := 0, 0
	for _, gk := range gkBins {
		gkSize += len(gk)
		gkB64Size += b64Size(len(gk))
	}
	rows := []bench.SizeRow{
		{Profile: profile, Artifact: "profile (name)", Binary: len(profile), Base64: b64Size(len(profile))},
		{Profile: profile, Artifact: "secret_key", Binary: len(skBin), Base64: b64Size(len(skBin))},
		{Profile: profile, Artifact: "public_key", Binary: len(pkBin), Base64: b64Size(len(pkBin))},
		{Profile: profile, Artifact: "relin_key", Binary: len(rlkBin), Base64: b64Size(len(rlkBin))},
		{Profile: profile, Artifact: "galois_keys (all)", Binary: gkSize, Base64: gkB64Size},
	}
	fresh, err := cc.EncryptScalar(0)
	if err != nil {
		return err
	}
	b64s := map[string]string{}
	add := func(name string, ct ckks.Ciphertext) error {
		bin, err := ct.MarshalBinary()
		if err != nil {
			return err
		}
		s, err := codec.CiphertextToB64(ct)
		if err != nil {
			return err
		}
		b64s[name] = s
		rows = append(rows, bench.SizeRow{Profile: profile, Artifact: name, Binary: len(bin), Base64: len(s)})
		return nil
	}
	for _, x := range []struct {
		n  string
		ct ckks.Ciphertext
	}{
		{"ct_balance_fresh", fresh}, {"ct_topup_amount", amt}, {"ct_quantity", cq}, {"ct_metadata", cmeta},
		{"ct_total", res.Total}, {"ct_balance_after_transact", res.Balance},
	} {
		if err := add(x.n, x.ct); err != nil {
			return err
		}
	}
	// request payloads as sent (JSON)
	act, _ := json.Marshal(apiclient.ActivateRequest{
		UserID: "bench-user", Profile: profile, PublicKey: base64.StdEncoding.EncodeToString(pkBin),
		RelinKey: base64.StdEncoding.EncodeToString(rlkBin), EncBalance: b64s["ct_balance_fresh"],
	})
	top, _ := json.Marshal(map[string]string{"enc_amount": b64s["ct_topup_amount"]})
	code := "COMBO"
	tx, _ := json.Marshal(apiclient.TransactRequest{ProductID: "P001", DiscountCode: &code, EncQuantity: b64s["ct_quantity"], EncMetadata: b64s["ct_metadata"]})
	txResp, _ := json.Marshal(map[string]string{"transaction_id": "01JXXXXXXXXXXXXXXXXXXXXXXX", "enc_total": b64s["ct_total"], "enc_balance": b64s["ct_balance_after_transact"]})
	for _, x := range []struct {
		n string
		b []byte
	}{{"json_activate_request", act}, {"json_topup_request", top}, {"json_transact_request", tx}, {"json_transact_response", txResp}} {
		rows = append(rows, bench.SizeRow{Profile: profile, Artifact: x.n, Binary: len(x.b), Base64: len(x.b)})
	}
	return bench.WriteSizes(raw, profile, rows)
}

func wasmSizes(raw string) error {
	repo, err := serverproc.RepoRoot()
	if err != nil {
		return err
	}
	b, err := os.ReadFile(filepath.Join(repo, "web", "public", "crypto.wasm")) // #nosec G304 -- fixed path inside the repository
	if err != nil {
		return err
	}
	var gz bytes.Buffer
	w, _ := gzip.NewWriterLevel(&gz, gzip.BestCompression)
	_, _ = w.Write(b)
	_ = w.Close()
	return bench.WriteSizes(raw, "all", []bench.SizeRow{
		{Profile: "all", Artifact: "crypto.wasm (raw / gzip)", Binary: len(b), Base64: gz.Len()},
	})
}

// fixture is read by bench/wasm/bench.mjs: a keyset in the bridge's
// loadKeyset format plus ciphertexts to decrypt.
type fixture struct {
	Profile    string          `json:"profile"`
	Note       string          `json:"note"`
	Keyset     json.RawMessage `json:"keyset"`
	CtBalance  string          `json:"ct_balance"`
	CtTotal    string          `json:"ct_total"`
	CtMetadata string          `json:"ct_metadata"`
}

func writeFixtures(dir, profile string, ks ckks.Keyset, res transact.Result, cmeta ckks.Ciphertext) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	keyset, err := ks.MarshalJSON()
	if err != nil {
		return err
	}
	f := fixture{Profile: profile, Note: "TEST ONLY benchmark keys, generated for this run", Keyset: keyset}
	if f.CtBalance, err = codec.CiphertextToB64(res.Balance); err != nil {
		return err
	}
	if f.CtTotal, err = codec.CiphertextToB64(res.Total); err != nil {
		return err
	}
	if f.CtMetadata, err = codec.CiphertextToB64(cmeta); err != nil {
		return err
	}
	return bench.WriteJSON(filepath.Join(dir, profile+".json"), f)
}

func e2e(api *apiclient.Client, profile string, o options, raw string) error {
	ctx := context.Background()
	id := fmt.Sprintf("bench-%s-%d", profile, time.Now().UnixNano()%1_000_000)
	u, err := shopclient.New(api, id, profile)
	if err != nil {
		return err
	}
	if _, err := u.Activate(ctx); err != nil {
		return err
	}
	if err := u.LoadCatalog(ctx); err != nil {
		return err
	}
	rec := &bench.Recorder{Profile: profile, Metric: "e2e"}
	// Topup 1000 (35 runs -> balance 35000), then Transact P005 x1 (5000):
	// balances stay within the safe range on every profile.
	if err := repeat(o, func(run int) error {
		start := monoclock.Now()
		_, err := u.Topup(ctx, 1000)
		d := monoclock.Since(start)
		if run > 0 {
			rec.Add("topup", run, d)
			rec.Add("topup.client_encrypt", run, u.Last.Encrypt)
			rec.Add("topup.client_decrypt", run, u.Last.Decrypt)
		}
		return err
	}); err != nil {
		return err
	}
	if err := repeat(o, func(run int) error {
		start := monoclock.Now()
		_, err := u.Transact(ctx, "P005", 1, "NONE")
		d := monoclock.Since(start)
		if run > 0 {
			rec.Add("transact", run, d)
			rec.Add("transact.client_encrypt", run, u.Last.Encrypt)
			rec.Add("transact.client_decrypt", run, u.Last.Decrypt)
		}
		return err
	}); err != nil {
		return err
	}
	return bench.WriteSamples(raw, rec.Samples)
}
