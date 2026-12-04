// Package service implements the five shop services on top of the store and
// the homomorphic evaluator. Every sensitive value is a ciphertext; the
// service never sees a secret key and has no way to decrypt.
package service

import (
	"container/list"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"regexp"
	"sync"
	"time"

	"github.com/filbertengyo/sisterpedia/internal/server/catalog"
	"github.com/filbertengyo/sisterpedia/internal/server/store"
	"github.com/filbertengyo/sisterpedia/internal/server/transact"
	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/oklog/ulid/v2"
)

// Error codes of the REST contract (docs/API_CONTRACT.md).
const (
	CodeInvalidJSON        = "invalid_json"
	CodeInvalidPayload     = "invalid_payload"
	CodeInvalidCart        = "invalid_cart"
	CodeContextMismatch    = "context_mismatch"
	CodePrivateKeyRejected = "secret_key_rejected"
	CodeEvaluationFailed   = "evaluation_failed"
	CodeAccountNotFound    = "account_not_found"
	CodeProductNotFound    = "product_not_found"
	CodeDiscountNotFound   = "discount_not_found"
	CodeAccountExists      = "account_exists"
	CodeInternal           = "internal_error"
)

// Error is a domain error carrying a contract error code. Detail never
// contains ciphertext or key material.
type Error struct {
	Code   string
	Detail string
}

func (e *Error) Error() string { return e.Code + ": " + e.Detail }

func fail(code, format string, args ...any) error {
	return &Error{Code: code, Detail: fmt.Sprintf(format, args...)}
}

// UserIDPattern is the accepted user_id format.
var UserIDPattern = regexp.MustCompile(`^[a-z0-9_-]{3,32}$`)

// ValidUserID reports whether id matches UserIDPattern.
func ValidUserID(id string) bool { return UserIDPattern.MatchString(id) }

// Service is the shop application layer.
type Service struct {
	profiles map[string]ckks.Profile
	names    []string
	store    *store.Store
	catalog  *catalog.Catalog
	maxB64   int
	now      func() time.Time

	locksMu sync.Mutex
	locks   map[string]*sync.Mutex

	cache *evalCache
}

// New builds a service that accepts exactly the given profiles.
func New(profiles []ckks.Profile, st *store.Store, cat *catalog.Catalog, maxB64 int) *Service {
	byName := make(map[string]ckks.Profile, len(profiles))
	names := make([]string, 0, len(profiles))

	for _, p := range profiles {
		byName[p.Name()] = p
		names = append(names, p.Name())
	}

	return &Service{
		profiles: byName, names: names, store: st, catalog: cat, maxB64: maxB64,
		now:   func() time.Time { return time.Now().UTC() },
		locks: map[string]*sync.Mutex{},
		cache: newEvalCache(16),
	}
}

// Catalog returns the public catalog.
func (s *Service) Catalog() *catalog.Catalog { return s.catalog }

// lock serializes all state-changing operations of one account so that
// concurrent requests cannot lose updates (read-evaluate-write).
func (s *Service) lock(userID string) func() {
	s.locksMu.Lock()

	m, ok := s.locks[userID]
	if !ok {
		m = &sync.Mutex{}
		s.locks[userID] = m
	}

	s.locksMu.Unlock()
	m.Lock()

	return m.Unlock
}

// decodeBlob decodes a raw (library-serialized) Base64 field.
func (s *Service) decodeBlob(field, b64 string) ([]byte, error) {
	if b64 == "" {
		return nil, fail(CodeInvalidPayload, "%s: empty string", field)
	}

	if len(b64) > s.maxB64 {
		return nil, fail(CodeInvalidPayload, "%s: %d characters exceeds limit %d", field, len(b64), s.maxB64)
	}

	b, err := base64.StdEncoding.Strict().DecodeString(b64)
	if err != nil {
		return nil, fail(CodeInvalidPayload, "%s: invalid base64", field)
	}

	return b, nil
}

func mapLoadErr(field string, err error) error {
	if errors.Is(err, ckks.ErrPrivateKeyMaterial) {
		return fail(CodePrivateKeyRejected, "%s contains secret key material; the secret key must never leave the client", field)
	}

	return fail(CodeInvalidPayload, "%s is not a valid object for this profile", field)
}

// loadCiphertext parses a client ciphertext and checks that it belongs to
// the profile, has exactly the default scale and, when fresh is set, sits at
// the top level.
func (s *Service) loadCiphertext(profile ckks.Profile, field, b64 string, fresh bool) (ckks.Ciphertext, error) {
	if b64 == "" {
		return ckks.Ciphertext{}, fail(CodeInvalidPayload, "%s: empty string", field)
	}

	if len(b64) > s.maxB64 {
		return ckks.Ciphertext{}, fail(CodeInvalidPayload, "%s: %d characters exceeds limit %d", field, len(b64), s.maxB64)
	}

	ct, err := codec.CiphertextFromB64(b64)
	if err != nil {
		if codec.IsPrivateKeyB64(b64) {
			return ckks.Ciphertext{}, fail(CodePrivateKeyRejected, "%s contains secret key material; the secret key must never leave the client", field)
		}

		return ckks.Ciphertext{}, mapLoadErr(field, err)
	}

	if ct.Profile().Name() != profile.Name() {
		return ckks.Ciphertext{}, fail(CodeContextMismatch, "%s was produced for profile %q, the account uses %q", field, ct.Profile().Name(), profile.Name())
	}

	if !ct.HasDefaultScale() {
		return ckks.Ciphertext{}, fail(CodeContextMismatch, "%s does not have the default scale 2^%d", field, profile.LogDefaultScale())
	}

	if fresh && !ct.IsFresh() {
		return ckks.Ciphertext{}, fail(CodeContextMismatch, "%s must be a fresh ciphertext at level %d (got %d)", field, profile.MaxLevel(), ct.Level())
	}

	return ct, nil
}

func (s *Service) marshal(ct ckks.Ciphertext) ([]byte, error) {
	b, err := ct.MarshalBinary()
	if err != nil {
		return nil, fail(CodeInternal, "marshal: %v", err)
	}

	return b, nil
}

// ActivateInput is the Activate request (Base64 fields).
type ActivateInput struct {
	UserID, Profile, PublicKey, RelinKey, EncBalance string
	// GaloisKeys holds the profile's rotation keys in order (2^0, 2^1, ...).
	GaloisKeys []string
}

// Activate registers an account with its public artifacts and Enc(0).
func (s *Service) Activate(ctx context.Context, in ActivateInput) (string, error) {
	unlock := s.lock(in.UserID)
	defer unlock()

	exists, err := s.store.Exists(ctx, in.UserID)
	if err != nil {
		return "", fail(CodeInternal, "store: %v", err)
	}

	if exists {
		return "", fail(CodeAccountExists, "account %q is already activated", in.UserID)
	}

	profile, ok := s.profiles[in.Profile]
	if !ok {
		return "", fail(CodeContextMismatch, "profile %q is not allowed (allowed: %v)", in.Profile, s.names)
	}

	pkBin, err := s.decodeBlob("public_key", in.PublicKey)
	if err != nil {
		return "", err
	}

	rlkBin, err := s.decodeBlob("relin_key", in.RelinKey)
	if err != nil {
		return "", err
	}

	if len(in.GaloisKeys) != profile.GaloisKeyCount() {
		return "", fail(CodeInvalidPayload, "galois_keys: profile %q needs %d keys, got %d", profile.Name(), profile.GaloisKeyCount(), len(in.GaloisKeys))
	}

	gkBins := make([][]byte, len(in.GaloisKeys))
	for i, gk := range in.GaloisKeys {
		gkBins[i], err = s.decodeBlob(fmt.Sprintf("galois_keys[%d]", i), gk)
		if err != nil {
			return "", err
		}
	}

	// The shape check inside NewPublicKeyset also rejects a secret key sent
	// in any key field.
	_, err = profile.NewPublicKeyset(pkBin, rlkBin, gkBins)
	if err != nil {
		return "", mapLoadErr("public_key/relin_key/galois_keys", err)
	}

	ct, err := s.loadCiphertext(profile, "enc_balance", in.EncBalance, false)
	if err != nil {
		return "", err
	}

	balBin, err := s.marshal(ct)
	if err != nil {
		return "", err
	}

	err = s.store.CreateAccount(ctx, store.Account{
		UserID: in.UserID, Profile: profile.Name(),
		PublicKey: pkBin, RelinKey: rlkBin, GaloisKeys: gkBins, EncBalance: balBin, CreatedAt: s.now(),
	})
	if errors.Is(err, store.ErrExists) {
		return "", fail(CodeAccountExists, "account %q is already activated", in.UserID)
	}

	if err != nil {
		return "", fail(CodeInternal, "store: %v", err)
	}

	return base64.StdEncoding.EncodeToString(balBin), nil
}

type account struct {
	profile ckks.Profile
	eval    *accountEval
	rec     store.Account
}

// accountEval bundles the server-side crypto of one account.
type accountEval struct {
	sc ckks.ServerCrypto
	ev ckks.Evaluator
}

// account loads an account and its (cached) evaluator.
func (s *Service) account(ctx context.Context, userID string) (*account, error) {
	rec, err := s.store.GetAccount(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return nil, fail(CodeAccountNotFound, "account %q is not activated", userID)
	}

	if err != nil {
		return nil, fail(CodeInternal, "store: %v", err)
	}

	profile, ok := s.profiles[rec.Profile]
	if !ok {
		return nil, fail(CodeContextMismatch, "account profile %q is no longer allowed", rec.Profile)
	}

	if e, ok := s.cache.get(userID); ok {
		return &account{profile: profile, eval: e, rec: rec}, nil
	}

	pks, err := profile.NewPublicKeyset(rec.PublicKey, rec.RelinKey, rec.GaloisKeys)
	if err != nil {
		return nil, fail(CodeInternal, "stored public artifacts: %v", err)
	}

	sc, err := pks.NewServerCrypto()
	if err != nil {
		return nil, fail(CodeInternal, "server crypto: %v", err)
	}

	e := &accountEval{sc: sc, ev: sc.NewEvaluator()}
	s.cache.put(userID, e)

	return &account{profile: profile, eval: e, rec: rec}, nil
}

func (s *Service) storedBalance(a *account) (ckks.Ciphertext, error) {
	var ct ckks.Ciphertext

	err := ct.UnmarshalBinary(a.rec.EncBalance)
	if err != nil {
		return ckks.Ciphertext{}, fail(CodeInternal, "stored balance: %v", err)
	}

	return ct, nil
}

// Balance returns the stored balance ciphertext (Base64).
func (s *Service) Balance(ctx context.Context, userID string) (string, error) {
	b, err := s.store.GetBalance(ctx, userID)
	if errors.Is(err, store.ErrNotFound) {
		return "", fail(CodeAccountNotFound, "account %q is not activated", userID)
	}

	if err != nil {
		return "", fail(CodeInternal, "store: %v", err)
	}

	return base64.StdEncoding.EncodeToString(b), nil
}

// Topup adds the encrypted amount to the encrypted balance. It also returns
// the time spent in the homomorphic evaluation.
func (s *Service) Topup(ctx context.Context, userID, encAmount string) (string, time.Duration, error) {
	unlock := s.lock(userID)
	defer unlock()

	a, err := s.account(ctx, userID)
	if err != nil {
		return "", 0, err
	}

	amount, err := s.loadCiphertext(a.profile, "enc_amount", encAmount, false)
	if err != nil {
		return "", 0, err
	}

	bal, err := s.storedBalance(a)
	if err != nil {
		return "", 0, err
	}

	start := time.Now()

	nb, err := transact.Topup(a.eval.ev, bal, amount)
	if err != nil {
		return "", 0, fail(CodeEvaluationFailed, "%v", err)
	}

	elapsed := time.Since(start)

	nbBin, err := s.marshal(nb)
	if err != nil {
		return "", 0, err
	}

	err = s.store.UpdateBalance(ctx, userID, nbBin, s.now())
	if err != nil {
		return "", 0, fail(CodeInternal, "store: %v", err)
	}

	return base64.StdEncoding.EncodeToString(nbBin), elapsed, nil
}

// TransactInput is the Transact request.
type TransactInput struct {
	UserID, ProductID, DiscountCode, EncQuantity, EncMetadata string
}

// TransactOutput is the Transact response.
type TransactOutput struct {
	TransactionID string
	EncTotal      string
	EncBalance    string
	EvalTime      time.Duration
}

// Transact computes the bill of one product homomorphically, debits the
// balance and appends the history entry atomically.
func (s *Service) Transact(ctx context.Context, in TransactInput) (TransactOutput, error) {
	unlock := s.lock(in.UserID)
	defer unlock()

	a, err := s.account(ctx, in.UserID)
	if err != nil {
		return TransactOutput{}, err
	}

	product, err := s.catalog.Product(in.ProductID)
	if err != nil {
		return TransactOutput{}, fail(CodeProductNotFound, "product %q is not in the catalog", in.ProductID)
	}

	discount, err := s.catalog.Discount(in.DiscountCode)
	if err != nil {
		return TransactOutput{}, fail(CodeDiscountNotFound, "discount %q is not in the catalog", in.DiscountCode)
	}

	cq, err := s.loadCiphertext(a.profile, "enc_quantity", in.EncQuantity, true)
	if err != nil {
		return TransactOutput{}, err
	}

	terms := transact.Terms(product, discount)

	return s.charge(ctx, a, in.UserID, in.EncMetadata, func(bal ckks.Ciphertext) (transact.Result, error) {
		return transact.Transact(a.eval.sc, a.eval.ev, bal, cq, terms)
	})
}

// BatchItem is one line of a TransactBatch cart (plaintext, like the single
// product of Transact). An empty discount code means NONE.
type BatchItem struct {
	ProductID, DiscountCode string
}

// TransactBatchInput is the TransactBatch request: the cart in slot order,
// the quantities as one vector ciphertext and the encrypted transaction log.
type TransactBatchInput struct {
	UserID        string
	Items         []BatchItem
	EncQuantities string
	EncMetadata   string
}

// TransactBatch bills a cart of several products in one homomorphic pass
// (slot i of EncQuantities is the quantity of Items[i]), debits the total
// from the balance and appends one history entry atomically.
func (s *Service) TransactBatch(ctx context.Context, in TransactBatchInput) (TransactOutput, error) {
	unlock := s.lock(in.UserID)
	defer unlock()

	a, err := s.account(ctx, in.UserID)
	if err != nil {
		return TransactOutput{}, err
	}

	limit := transact.MaxCartItems(a.profile)

	if len(in.Items) == 0 {
		return TransactOutput{}, fail(CodeInvalidCart, "items: the cart is empty")
	}

	if len(in.Items) > limit {
		return TransactOutput{}, fail(CodeInvalidCart, "items: %d items, profile %q allows at most %d", len(in.Items), a.profile.Name(), limit)
	}

	terms := make([]transact.BillTerms, len(in.Items))
	seen := make(map[string]bool, len(in.Items))

	for i, it := range in.Items {
		if seen[it.ProductID] {
			return TransactOutput{}, fail(CodeInvalidCart, "items[%d]: product %q is already in the cart", i, it.ProductID)
		}

		seen[it.ProductID] = true

		product, err := s.catalog.Product(it.ProductID)
		if err != nil {
			return TransactOutput{}, fail(CodeProductNotFound, "items[%d]: product %q is not in the catalog", i, it.ProductID)
		}

		discount, err := s.catalog.Discount(it.DiscountCode)
		if err != nil {
			return TransactOutput{}, fail(CodeDiscountNotFound, "items[%d]: discount %q is not in the catalog", i, it.DiscountCode)
		}

		terms[i] = transact.Terms(product, discount)
	}

	cq, err := s.loadCiphertext(a.profile, "enc_quantities", in.EncQuantities, true)
	if err != nil {
		return TransactOutput{}, err
	}

	return s.charge(ctx, a, in.UserID, in.EncMetadata, func(bal ckks.Ciphertext) (transact.Result, error) {
		return transact.TransactBatch(a.eval.sc, a.eval.ev, bal, cq, terms)
	})
}

func (s *Service) charge(ctx context.Context, a *account, userID, encMetadata string, bill func(ckks.Ciphertext) (transact.Result, error)) (TransactOutput, error) {
	cm, err := s.loadCiphertext(a.profile, "enc_metadata", encMetadata, false)
	if err != nil {
		return TransactOutput{}, err
	}

	bal, err := s.storedBalance(a)
	if err != nil {
		return TransactOutput{}, err
	}

	start := time.Now()

	res, err := bill(bal)
	if err != nil {
		return TransactOutput{}, fail(CodeEvaluationFailed, "%v", err)
	}

	elapsed := time.Since(start)

	totalBin, err := s.marshal(res.Total)
	if err != nil {
		return TransactOutput{}, err
	}

	balBin, err := s.marshal(res.Balance)
	if err != nil {
		return TransactOutput{}, err
	}

	metaBin, err := s.marshal(cm)
	if err != nil {
		return TransactOutput{}, err
	}

	t, err := s.store.ApplyTransaction(ctx, userID, balBin, store.Transaction{
		ID: ulid.Make().String(), EncMetadata: metaBin, EncTotal: totalBin, CreatedAt: s.now(),
	})
	if err != nil {
		return TransactOutput{}, fail(CodeInternal, "store: %v", err)
	}

	return TransactOutput{
		TransactionID: t.ID,
		EncTotal:      base64.StdEncoding.EncodeToString(totalBin),
		EncBalance:    base64.StdEncoding.EncodeToString(balBin),
		EvalTime:      elapsed,
	}, nil
}

// HistoryItem is one GetTransact entry (Base64 ciphertexts).
type HistoryItem struct {
	TransactionID string
	EncMetadata   string
	EncTotal      string
	CreatedAt     time.Time
}

// History returns the account's transactions from oldest to newest.
func (s *Service) History(ctx context.Context, userID string) ([]HistoryItem, error) {
	exists, err := s.store.Exists(ctx, userID)
	if err != nil {
		return nil, fail(CodeInternal, "store: %v", err)
	}

	if !exists {
		return nil, fail(CodeAccountNotFound, "account %q is not activated", userID)
	}

	txs, err := s.store.ListTransactions(ctx, userID)
	if err != nil {
		return nil, fail(CodeInternal, "store: %v", err)
	}

	out := make([]HistoryItem, 0, len(txs))
	for _, t := range txs {
		out = append(out, HistoryItem{
			TransactionID: t.ID,
			EncMetadata:   base64.StdEncoding.EncodeToString(t.EncMetadata),
			EncTotal:      base64.StdEncoding.EncodeToString(t.EncTotal),
			CreatedAt:     t.CreatedAt,
		})
	}

	return out, nil
}

// evalCache is a small LRU of per-account evaluators (the relinearization key
// is several MiB, so reloading it on every request would be wasteful).
type evalCache struct {
	mu    sync.Mutex
	cap   int
	ll    *list.List
	items map[string]*list.Element
}

type cacheEntry struct {
	key string
	ev  *accountEval
}

func newEvalCache(capacity int) *evalCache {
	return &evalCache{cap: capacity, ll: list.New(), items: map[string]*list.Element{}}
}

func (c *evalCache) get(key string) (*accountEval, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		c.ll.MoveToFront(el)

		entry, _ := el.Value.(*cacheEntry)

		return entry.ev, true
	}

	return nil, false
}

func (c *evalCache) put(key string, ev *accountEval) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if el, ok := c.items[key]; ok {
		entry, _ := el.Value.(*cacheEntry)
		entry.ev = ev
		c.ll.MoveToFront(el)

		return
	}

	c.items[key] = c.ll.PushFront(&cacheEntry{key: key, ev: ev})

	for c.ll.Len() > c.cap {
		last := c.ll.Back()
		c.ll.Remove(last)

		entry, _ := last.Value.(*cacheEntry)
		delete(c.items, entry.key)
	}
}
