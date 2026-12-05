// Package shopclient is the native (Go) counterpart of the browser shop
// module (web/lib/crypto/shop): it generates keys, encrypts inputs, calls the
// REST API and decrypts results. It runs in a trusted process separate from
// the server (end-to-end tests, benchmarks) and uses the same pkg/ckks and
// pkg/contract code that is compiled to WebAssembly for the browser.
package shopclient

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"time"

	"github.com/filbertengyo/sisterpedia/internal/apiclient"
	"github.com/filbertengyo/sisterpedia/pkg/ckks"
	"github.com/filbertengyo/sisterpedia/pkg/codec"
	"github.com/filbertengyo/sisterpedia/pkg/contract"
	"github.com/filbertengyo/sisterpedia/pkg/monoclock"
)

// Timings records client-side crypto durations of the last operation.
type Timings struct {
	Encrypt time.Duration
	Decrypt time.Duration
	Total   time.Duration
}

// User is one account on the client side (keys never leave this struct
// except through SaveKeys).
type User struct {
	ID      string
	Profile string
	Keys    ckks.Keyset
	Crypto  ckks.ClientCrypto
	API     *apiclient.Client
	Catalog apiclient.Catalog
	Last    Timings
}

// New generates a fresh keyset for profile and returns an unactivated user.
func New(api *apiclient.Client, id, profile string) (*User, error) {
	p, err := ckks.GetProfile(profile)
	if err != nil {
		return nil, err
	}

	ks, err := p.GenKeys()
	if err != nil {
		return nil, err
	}

	return fromKeys(api, id, ks)
}

func fromKeys(api *apiclient.Client, id string, ks ckks.Keyset) (*User, error) {
	cc, err := ks.NewClientCrypto()
	if err != nil {
		return nil, err
	}

	return &User{ID: id, Profile: ks.Profile().Name(), Keys: ks, Crypto: cc, API: api}, nil
}

// MaxValue is the largest absolute value the client encrypts. Beyond the
// limit of the profile a CKKS value overflows silently at the lowest level
// (docs/PARAMS.md), so the client refuses it, like the browser shop module.
const MaxValue = 500_000

// ErrValueOutOfRange is returned when a value to encrypt is not finite or
// exceeds MaxValue.
var ErrValueOutOfRange = errors.New("value out of range")

// CheckRange rejects values that are not finite or exceed MaxValue.
func CheckRange(values ...float64) error {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > MaxValue {
			return fmt.Errorf("%w: |value| must be finite and at most %d", ErrValueOutOfRange, MaxValue)
		}
	}

	return nil
}

// KeysetFile is the name of the key file written by SaveKeys.
const KeysetFile = "keyset.json"

// SaveKeys writes the keyset (it contains the secret key) to dir/keyset.json,
// the same JSON the browser keeps in IndexedDB.
func (u *User) SaveKeys(dir string) error {
	raw, err := u.Keys.MarshalJSON()
	if err != nil {
		return err
	}

	err = os.MkdirAll(dir, 0o700)
	if err != nil {
		return err
	}

	return os.WriteFile(filepath.Join(dir, KeysetFile), raw, 0o600)
}

// LoadKeys reloads a user from a key directory written by SaveKeys
// (no new key generation). The keys are validated, including that the
// public key and relinearization key belong to the secret key.
func LoadKeys(api *apiclient.Client, id, dir string) (*User, error) {
	raw, err := os.ReadFile(filepath.Join(dir, KeysetFile)) // #nosec G304 -- test/bench key directory
	if err != nil {
		return nil, err
	}

	ks, err := codec.KeysetFromJSON(string(raw))
	if err != nil {
		return nil, err
	}

	return fromKeys(api, id, ks)
}

// ActivateRequest builds the Activate payload (no secret key in it).
func (u *User) ActivateRequest() (apiclient.ActivateRequest, error) {
	pk, rlk, gks, err := u.Keys.ExportPublic().Parts()
	if err != nil {
		return apiclient.ActivateRequest{}, err
	}

	zero, err := u.Crypto.EncryptScalar(0)
	if err != nil {
		return apiclient.ActivateRequest{}, err
	}

	zb, err := codec.CiphertextToB64(zero)
	if err != nil {
		return apiclient.ActivateRequest{}, err
	}

	galoisKeys := make([]string, len(gks))
	for i, gk := range gks {
		galoisKeys[i] = base64.StdEncoding.EncodeToString(gk)
	}

	return apiclient.ActivateRequest{
		UserID:     u.ID,
		Profile:    u.Profile,
		PublicKey:  base64.StdEncoding.EncodeToString(pk),
		RelinKey:   base64.StdEncoding.EncodeToString(rlk),
		GaloisKeys: galoisKeys,
		EncBalance: zb,
	}, nil
}

// Activate registers the account with Enc(0) and returns the decrypted
// initial balance.
func (u *User) Activate(ctx context.Context) (float64, error) {
	req, err := u.ActivateRequest()
	if err != nil {
		return 0, err
	}

	resp, err := u.API.Activate(ctx, req)
	if err != nil {
		return 0, err
	}

	if cat, err := u.API.Catalog(ctx); err == nil {
		u.Catalog = cat
	}

	return u.DecryptB64(resp.EncBalance)
}

// LoadCatalog fetches the public catalog.
func (u *User) LoadCatalog(ctx context.Context) error {
	cat, err := u.API.Catalog(ctx)
	if err != nil {
		return err
	}

	u.Catalog = cat

	return nil
}

// EncryptB64 encrypts a vector and returns its Base64 serialization.
func (u *User) EncryptB64(values ...float64) (string, error) {
	if err := CheckRange(values...); err != nil {
		return "", err
	}

	ct, err := u.Crypto.EncryptVector(values)
	if err != nil {
		return "", err
	}

	return codec.CiphertextToB64(ct)
}

// LoadB64 decodes and validates a Base64 ciphertext.
func (u *User) LoadB64(b64 string) (ckks.Ciphertext, error) {
	return codec.CiphertextFromB64(b64)
}

// DecryptB64 decrypts slot 0 of a Base64 ciphertext (raw value).
func (u *User) DecryptB64(b64 string) (float64, error) {
	ct, err := u.LoadB64(b64)
	if err != nil {
		return 0, err
	}

	return u.Crypto.DecryptScalar(ct)
}

// Balance calls CheckBalance and decrypts the result.
func (u *User) Balance(ctx context.Context) (float64, error) {
	start := monoclock.Now()
	resp, err := u.API.Balance(ctx, u.ID)
	if err != nil {
		return 0, err
	}
	d := monoclock.Now()
	v, err := u.DecryptB64(resp.EncBalance)
	u.Last = Timings{Decrypt: monoclock.Since(d), Total: monoclock.Since(start)}
	return v, err
}

// Topup encrypts amount, calls Topup and decrypts the new balance.
func (u *User) Topup(ctx context.Context, amount float64) (float64, error) {
	start := monoclock.Now()
	enc, err := u.EncryptB64(amount)
	if err != nil {
		return 0, err
	}
	tEnc := monoclock.Since(start)
	resp, err := u.API.Topup(ctx, u.ID, enc)
	if err != nil {
		return 0, err
	}
	d := monoclock.Now()
	v, err := u.DecryptB64(resp.EncBalance)
	u.Last = Timings{Encrypt: tEnc, Decrypt: monoclock.Since(d), Total: monoclock.Since(start)}
	return v, err
}

// TransactResult holds the decrypted outcome of a transaction.
type TransactResult struct {
	TransactionID string
	Total         float64 // raw
	Balance       float64 // raw
}

// Transact encrypts quantity and metadata, calls Transact and decrypts the
// total and the new balance. The metadata is the encrypted transaction log
// (pkg/contract) holding the product ID, quantity and discount code.
func (u *User) Transact(ctx context.Context, productID string, quantity int, discount string) (TransactResult, error) {
	start := monoclock.Now()

	encQ, err := u.EncryptB64(float64(quantity))
	if err != nil {
		return TransactResult{}, err
	}

	meta, err := u.encryptMetadata(productID, quantity, discount)
	if err != nil {
		return TransactResult{}, err
	}

	encM, err := codec.CiphertextToB64(meta)
	if err != nil {
		return TransactResult{}, err
	}

	tEnc := monoclock.Since(start)

	req := apiclient.TransactRequest{ProductID: productID, EncQuantity: encQ, EncMetadata: encM}
	if discount != "" {
		req.DiscountCode = &discount
	}

	resp, err := u.API.Transact(ctx, u.ID, req)
	if err != nil {
		return TransactResult{}, err
	}

	d := monoclock.Now()

	total, err := u.DecryptB64(resp.EncTotal)
	if err != nil {
		return TransactResult{}, err
	}

	bal, err := u.DecryptB64(resp.EncBalance)
	if err != nil {
		return TransactResult{}, err
	}

	u.Last = Timings{Encrypt: tEnc, Decrypt: monoclock.Since(d), Total: monoclock.Since(start)}

	return TransactResult{TransactionID: resp.TransactionID, Total: total, Balance: bal}, nil
}

// CartItem is one line of a batch purchase. An empty DiscountCode means NONE.
type CartItem struct {
	ProductID    string
	Quantity     int
	DiscountCode string
}

// TransactBatchRequest encrypts a cart without sending it: the quantities as
// one vector (slot i = items[i]) and every item in one transaction log. The
// cart is not checked here (size, duplicates): the server does that.
func (u *User) TransactBatchRequest(items []CartItem) (apiclient.TransactBatchRequest, error) {
	quantities := make([]float64, len(items))
	lines := make([]contract.TransactionItem, len(items))
	reqItems := make([]apiclient.TransactBatchItem, len(items))

	for i, it := range items {
		quantities[i] = float64(it.Quantity)
		lines[i] = contract.TransactionItem{ProductNumber: it.ProductID, Quantity: it.Quantity, DiscountNumber: it.DiscountCode}
		reqItems[i] = apiclient.TransactBatchItem{ProductID: it.ProductID}

		if it.DiscountCode != "" {
			code := it.DiscountCode
			reqItems[i].DiscountCode = &code
		}
	}

	encQ, err := u.EncryptB64(quantities...)
	if err != nil {
		return apiclient.TransactBatchRequest{}, err
	}

	meta, err := contract.EncryptTransactionLog(u.Crypto, contract.TransactionLog{Items: lines})
	if err != nil {
		return apiclient.TransactBatchRequest{}, err
	}

	encM, err := codec.CiphertextToB64(meta)
	if err != nil {
		return apiclient.TransactBatchRequest{}, err
	}

	return apiclient.TransactBatchRequest{Items: reqItems, EncQuantities: encQ, EncMetadata: encM}, nil
}

// TransactBatch buys a cart in one purchase (POST …/transactions/batch) and
// decrypts slot 0 of the total and the new balance, the only meaningful
// slots.
func (u *User) TransactBatch(ctx context.Context, items []CartItem) (TransactResult, error) {
	start := monoclock.Now()

	req, err := u.TransactBatchRequest(items)
	if err != nil {
		return TransactResult{}, err
	}

	tEnc := monoclock.Since(start)

	resp, err := u.API.TransactBatch(ctx, u.ID, req)
	if err != nil {
		return TransactResult{}, err
	}

	d := monoclock.Now()

	total, err := u.DecryptB64(resp.EncTotal)
	if err != nil {
		return TransactResult{}, err
	}

	bal, err := u.DecryptB64(resp.EncBalance)
	if err != nil {
		return TransactResult{}, err
	}

	u.Last = Timings{Encrypt: tEnc, Decrypt: monoclock.Since(d), Total: monoclock.Since(start)}

	return TransactResult{TransactionID: resp.TransactionID, Total: total, Balance: bal}, nil
}

// HistoryEntry is a decrypted GetTransact entry.
type HistoryEntry struct {
	TransactionID string
	CreatedAt     string
	Items         []HistoryItem
	Uncertain     bool
	Total         float64 // raw
}

// HistoryItem is one line of a decrypted transaction log.
type HistoryItem struct {
	ProductID    string
	Quantity     int
	DiscountCode string // "NONE" when the log holds an empty code
}

// History calls GetTransact and decrypts metadata and totals. Uncertain is set
// when the decrypted metadata is noisier than contract.WarnNoiseTolerance.
// An empty discount code means NONE.
func (u *User) History(ctx context.Context) ([]HistoryEntry, error) {
	resp, err := u.API.History(ctx, u.ID)
	if err != nil {
		return nil, err
	}

	out := make([]HistoryEntry, 0, len(resp.Transactions))

	for _, t := range resp.Transactions {
		metaCt, err := u.LoadB64(t.EncMetadata)
		if err != nil {
			return nil, err
		}

		log, err := contract.DecryptTransactionLog(u.Crypto, metaCt)
		if err != nil {
			return nil, err
		}

		total, err := u.DecryptB64(t.EncTotal)
		if err != nil {
			return nil, err
		}

		items := make([]HistoryItem, len(log.Items))
		for i, it := range log.Items {
			code := it.DiscountNumber
			if code == "" {
				code = "NONE"
			}

			items[i] = HistoryItem{ProductID: it.ProductNumber, Quantity: it.Quantity, DiscountCode: code}
		}

		out = append(out, HistoryEntry{
			TransactionID: t.TransactionID, CreatedAt: t.CreatedAt,
			Items: items, Uncertain: log.IsNoisy, Total: total,
		})
	}

	return out, nil
}

// IsCode reports whether err is an API error with the given status and code.
func IsCode(err error, status int, code string) bool {
	var e *apiclient.Error

	return errors.As(err, &e) && e.Status == status && e.Code == code
}

// EncryptMetadataB64 encrypts the transaction log (product ID, quantity and
// discount code, an empty code meaning NONE) the same way Transact does.
func (u *User) EncryptMetadataB64(productID string, quantity int, discount string) (string, error) {
	meta, err := u.encryptMetadata(productID, quantity, discount)
	if err != nil {
		return "", err
	}

	return codec.CiphertextToB64(meta)
}

func (u *User) encryptMetadata(productID string, quantity int, discount string) (ckks.Ciphertext, error) {
	return contract.EncryptTransactionLog(u.Crypto, contract.TransactionLog{
		Items: []contract.TransactionItem{{ProductNumber: productID, Quantity: quantity, DiscountNumber: discount}},
	})
}
