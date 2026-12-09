# Sisterpedia - FHE (CKKS) Online Shop

[![CI](https://github.com/filbertengyo/sisterpedia/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/filbertengyo/sisterpedia/actions/workflows/ci.yml)
[![Docker](https://github.com/filbertengyo/sisterpedia/actions/workflows/docker.yml/badge.svg?branch=main)](https://github.com/filbertengyo/sisterpedia/actions/workflows/docker.yml)
[![Security](https://github.com/filbertengyo/sisterpedia/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/filbertengyo/sisterpedia/actions/workflows/security.yml)

## 1. What it is

**Sisterpedia** is an online shop (it sells "sisters" from anime) built for the IF4020 Cryptography final project (2026/2027). Balances, top-ups, quantities and bills stay **encrypted** from the browser to the database. The server computes the bill and updates the balance directly on ciphertexts with the CKKS homomorphic encryption scheme and never holds a secret key; decryption only happens in the user's browser.

The bill of a purchase is `t = (p × q × (1 − d)) − k` (price `p`, quantity `q`, discount fraction `d`, fixed reduction `k`) and the new balance is `balance − t`. Example: 2 × P001 (12500) with `COMBO` (10 % and 500 off) costs 12500 × 2 × 0.9 − 500 = 22000.

Five services: **Activate**, **CheckBalance**, **Topup**, **Transact**, **GetTransact**. Bonus features: Transact also takes a whole cart (up to 16 products) in one request, billed with CKKS SIMD slots and rotations, and the API is documented on a public site (section 8).

Report: [`docs/13523123_13523161_13523163_Tugas4_IF4020.pdf`](docs/13523123_13523161_13523163_Tugas4_IF4020.pdf).

### Architecture

```mermaid
flowchart LR
  subgraph Browser["Browser (trusted: the only place with the secret key)"]
    GUI["Next.js GUI (React)"]
    Worker["Web Worker<br/>Lattigo CKKS as WebAssembly<br/>generate keys, encrypt, decrypt"]
    IDB[("IndexedDB<br/>secret key and public keys")]
    GUI <-->|"plain values / ciphertext"| Worker
    Worker <--> IDB
  end

  subgraph Web["web container :3000"]
    Next["Next.js server<br/>GUI files and crypto.wasm"]
  end

  subgraph Server["server container :8000 (untrusted: public keys and ciphertext only)"]
    API["Go REST API (chi)"]
    Eval["Evaluator (Lattigo CKKS)<br/>add, multiply, relinearize,<br/>rescale, rotate"]
    DB[("SQLite<br/>public keys, encrypted balance,<br/>encrypted history")]
    API --> Eval
    API --> DB
  end

  Next -->|"serves the GUI and crypto.wasm"| Browser
  GUI -->|"JSON over HTTP, ciphertext only (CORS)"| API
```

- **web** (`web/`): Next.js GUI. It also serves the WebAssembly crypto bundle (`crypto.wasm`).
- **browser crypto** (`cmd/wasm` + `web/lib/crypto`): key generation, encode/encrypt and decrypt/decode inside a Web Worker. The secret key lives only in the browser (IndexedDB) and is never sent anywhere. There is nothing to install besides the browser.
- **server** (`cmd/server`): REST API and persistent storage (SQLite). It holds public keys and ciphertexts.
- The same `pkg/ckks` and `pkg/codec` code is compiled natively for the server and to WebAssembly for the browser, so serialized keys and ciphertexts are compatible.

### CKKS parameters

Two profiles, defined in `config/profiles.yaml` (not in code) and chosen per account at activation:

| | `p1` (default) | `p2` |
|---|---|---|
| Ring degree N | 2^13 | 2^14 |
| Modulus chain `log_q` | 60, 40, 40 | 60, 40, 40, 40 |
| Special modulus `log_p` | 61 | 61 |
| Default scale | 2^40 | 2^40 |
| Multiplicative depth | 2 (exactly what a bill needs) | 3 (one spare level) |
| Rotation (Galois) keys | 4 | 4 |
| Ciphertext (binary) | 384 KiB | 1024 KiB |
| Public key / relinearization key (binary) | 512 KiB / 1536 KiB | 1280 KiB / 5120 KiB |

The GUI refuses values above 500 000 (a CKKS value can overflow silently beyond that). The catalog (`data/catalog.json`) has 26 products (`P001`-`P026`) and four discount codes: `NONE`, `DISC10` (10 %), `FLAT500` (500 off) and `COMBO` (10 % and 500 off).

## 2. Tech stack

| Layer | Technology |
|---|---|
| FHE library | [Lattigo](https://github.com/tuneinsight/lattigo) v6.2.0 (Go, CKKS, built-in NTT) |
| Server | Go 1.26, [chi](https://github.com/go-chi/chi) v5 router, SQLite through the pure-Go driver [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) (no cgo) |
| Browser crypto | the same Go code compiled to WebAssembly (`GOOS=js GOARCH=wasm`), run in a Web Worker; keys in IndexedDB |
| GUI | Next.js 16 (App Router, standalone output), React 19, TypeScript 5 |
| Tests | Go `testing`, Vitest 4, Playwright |
| Packaging | Docker and Docker Compose (alpine, node 24) |
| CI | GitHub Actions: lint, tests, Docker smoke test, quick end-to-end, security scans, API docs |
| API docs | OpenAPI 3.1, Astro Starlight, starlight-openapi, doc2go, GitHub Pages |

## 3. Dependencies

Tools you need:
- **To run the stack:** Docker with Compose.
- **For development and tests:** Go 1.26 or newer, Node.js 24, GNU make, and optionally a C compiler (`gcc`) so that `make test` can use the race detector. On Windows run the Go commands inside WSL or use `scripts/*.ps1`.
- **For the GUI tests:** a Chromium for Playwright (`cd web && npx playwright install chromium`).

Direct library dependencies (exact versions and checksums: `go.mod`, `go.sum`, `web/package-lock.json`, `apidocs/package-lock.json`):

| Where | Libraries |
|---|---|
| Go (`go.mod`) | `github.com/tuneinsight/lattigo/v6` v6.2.0, `github.com/go-chi/chi/v5` v5.5.0, `modernc.org/sqlite` v1.64.0, `github.com/oklog/ulid/v2` v2.1.2, `gopkg.in/yaml.v3` v3.0.1 |
| Web (`web/package.json`) | `next` 16.4.6, `react` and `react-dom` 19.3.1, `jszip` 3.10.2; dev: `typescript` 5, `eslint` 9, `eslint-config-next` 16.4.6, `vitest` 4.1.12, `@playwright/test` 1.65, `fake-indexeddb` 6.2.8 |
| API docs (`apidocs/package.json`) | `astro` 7.4.14, `@astrojs/starlight` 0.43.2, `starlight-openapi` 0.27.1, `sharp` 0.35.6; `doc2go` v0.12.2 (run through `go run`) |

Do not upgrade Lattigo without re-running the serialization tests: the key and ciphertext formats depend on its version (Dependabot is configured to skip its minor and major versions).

## 4. Run it

```bash
cp .env.example .env        # optional, defaults work
docker compose up --build   # GUI http://localhost:3000, server http://localhost:8000
docker compose down         # stop; accounts are kept in the server_data volume
docker compose down -v      # stop and reset all server data
```

Open the GUI at **`http://localhost:3000`** (not `127.0.0.1`: the server only allows the `localhost` origin through CORS). A reset does not remove the keys stored in the browser; delete them from the GUI or clear the site data of the page.

Configuration (environment variables, see `.env.example`):

| Variable | Default | Meaning |
|---|---|---|
| `SERVER_ADDR` | `:8000` | Listen address of the server |
| `DB_PATH` | `/data/shop.db` in Docker | SQLite file |
| `CATALOG_PATH` | `data/catalog.json` | Products and discount rules |
| `ALLOWED_PROFILES` | `p1,p2` | CKKS profiles the server accepts |
| `MAX_BODY_BYTES` | 50331648 (48 MiB) | Request size limit (an Activate on `p2` is about 36 MiB) |
| `ALLOWED_ORIGIN` | `http://localhost:3000` | The single origin allowed by CORS |
| `NEXT_PUBLIC_SERVER_API` | `http://localhost:8000` | Server address as seen by the browser; **baked in at build time**, so rebuild with `--build` after changing it |

Without Docker (Linux/WSL):
```bash
make run-server   # server on :8000
make web-dev      # builds crypto.wasm, then next dev on :3000
```

## 5. Using the GUI

The GUI is in Indonesian. The top menu has **Katalog**, **Pesanan**, **Dompet** and **Akun**, and a cart button. Everything is encrypted and decrypted in your browser; no value you type leaves it in plaintext. The screenshots are in `report/figures/gui`.

| What to do | Screen |
|---|---|
| **1. Create an account** (menu *Akun* → *Buat akun belanja*). Enter an ID of 3-32 characters (`a-z`, `0-9`, `_`, `-`). The browser generates the keys, stores them in IndexedDB, and sends only the public keys and an encrypted zero balance (`Activate`). The profile is `p1` unless you switch on the technical view (step 9) and pick `p2`. | <img src="report/figures/gui/01-activate.png" width="420" alt="01-activate.png"> |
| **2. Use several accounts.** *Akun di browser ini* lists the accounts whose keys are in this browser; select one to act as that user. Each account has its own keys, so one account cannot decrypt another's data. The wallet of a `p2` account looks the same, but its ciphertexts are larger. | <img src="report/figures/gui/07-two-users.png" width="420" alt="07-two-users.png"> |
| **3. Check the balance and top up** (menu *Dompet*). *Perbarui saldo* fetches the encrypted balance (`CheckBalance`) and decrypts it in the browser; a new account has 0. Under *Isi saldo* enter an amount (up to 2 decimals, at most 500 000). The amount is encrypted before it is sent and added to the balance by the server (`Topup`). | <img src="report/figures/gui/03-topup.png" width="420" alt="03-topup.png"> |
| **4. Browse the catalog** (menu *Katalog*). Open a product, choose a quantity (1-1000) and add it to the cart. You need an account first. | <img src="report/figures/gui/15-catalog.png" width="420" alt="15-catalog.png"><br><br><img src="report/figures/gui/16-product-detail.png" width="420" alt="16-product-detail.png"> |
| **5. Review the cart** (cart button, *Keranjang*). Change quantities, choose a discount code per line (`NONE`, `DISC10`, `FLAT500`, `COMBO`) and check the estimated total. The cart holds up to 16 products and is stored with the account's keys in the browser. | <img src="report/figures/gui/26-cart.png" width="420" alt="26-cart.png"> |
| **6. Pay** (*Bayar dengan saldo*). One product is sent as a single `Transact`, several products as one batched `Transact` (all quantities in one ciphertext). The page shows the encrypted bill and balance and what the browser decrypted from them. The server does not check that the balance is enough: the balance can go negative, and the GUI warns about it after decrypting (second image). | <img src="report/figures/gui/27-cart-receipt.png" width="420" alt="27-cart-receipt.png"><br><br><img src="report/figures/gui/08-negative-balance.png" width="420" alt="08-negative-balance.png"> |
| **7. Read the history** (menu *Pesanan* → *Pesanan saya*, `GetTransact`). The browser decrypts the items (product, quantity, discount) and the total of every order. *Lihat* shows the ciphertexts of an order. | <img src="report/figures/gui/05-gettransact.png" width="420" alt="05-gettransact.png"> |
| **8. Back up the keys** (*Akun* → *Kunci akun*). *Export* downloads a zip with the account's keys after a warning: **it contains the secret key**, so keep it private. *Import* restores an account from a zip (enter the account ID, choose the file), for example in another browser; the second image is an account restored this way, with its history decrypted. *Delete* removes the keys from this browser; without a backup the balance and history of that account can no longer be decrypted, and clearing the browser's site data has the same effect. | <img src="report/figures/gui/12-export-warning.png" width="420" alt="12-export-warning.png"><br><br><img src="report/figures/gui/13-import-restored.png" width="420" alt="13-import-restored.png"> |
| **9. See that only ciphertext travels.** The switch *Detail teknis* in the header shows ciphertext previews and sizes, the profile choice and the log of every request sent to the server (path, status, time, bytes). | <img src="report/figures/gui/06-request-log.png" width="420" alt="06-request-log.png"> |
| **10. Errors** are shown in a banner with the reason: an invalid account ID (first image), an amount or bill above the limit of 500 000 (second image), an existing account ID, an unknown account, or an unreachable server. | <img src="report/figures/gui/09-error-invalid-id.png" width="380" alt="09-error-invalid-id.png"><br><br><img src="report/figures/gui/11-error-overflow-guard.png" width="380" alt="11-error-overflow-guard.png"> |

Key backup format (zip, version 2): `metadata.json`, `secret.key`, `public.key`, `relin.key` and `galois-0.key` … `galois-3.key`. The browser validates the names, the size (at most 48 MiB) and that all keys belong to the same keyset before importing.

## 6. REST API contract

The server speaks JSON over HTTP on port 8000. The full machine-readable contract is [`docs/openapi.yaml`](docs/openapi.yaml) (OpenAPI 3.1, with field types, examples and every error), shown as a browsable site at **https://filbertengyo.github.io/sisterpedia/api/**.

Common rules:
- Bodies are `application/json` with exactly one object; unknown fields are rejected. Binary values are standard Base64.
- `public_key`, `relin_key` and `galois_keys` are raw Lattigo serializations. Every `enc_*` field is a ciphertext envelope (profile name plus library serialization). A ciphertext is about 513 KiB of Base64 on `p1` and 1.3 MiB on `p2`.
- A ciphertext must be made with the account's profile and have the default scale (2^40); `enc_quantity` must also be fresh. Otherwise the answer is `400 context_mismatch`.
- A request that fails changes nothing; a balance update and its history entry are stored atomically.
- No authentication: confidentiality comes from the encryption. CORS only allows `ALLOWED_ORIGIN`.
- Errors are `{"error": "<code>", "detail": "<text>"}`; the text never contains ciphertext.

| Service | Request | Body | Success response |
|---|---|---|---|
| Health | `GET /healthz` | none | `200` `{status, service}` |
| Catalog | `GET /catalog` | none | `200` `{products[], discounts[]}` |
| **Activate** | `POST /accounts` | `{user_id, profile, public_key, relin_key, galois_keys[4], enc_balance}` | `201` `{status:"activated", user_id, enc_balance}` |
| **CheckBalance** | `GET /accounts/{user_id}/balance` | none | `200` `{user_id, enc_balance}` |
| **Topup** | `POST /accounts/{user_id}/topup` | `{enc_amount}` | `200` `{user_id, enc_balance}` |
| **Transact** (one product) | `POST /accounts/{user_id}/transactions` | `{product_id, discount_code?, enc_quantity, enc_metadata}` | `201` `{transaction_id, enc_total, enc_balance}` |
| **Transact** (cart, 1-16 products) | `POST /accounts/{user_id}/transactions/batch` | `{items:[{product_id, discount_code?}], enc_quantities, enc_metadata}` | `201` `{transaction_id, enc_total, enc_balance}` (the total and balance are in slot 0) |
| **GetTransact** | `GET /accounts/{user_id}/transactions` | none | `200` `{user_id, transactions:[{transaction_id, enc_metadata, enc_total, created_at}]}` |

`user_id` matches `^[a-z0-9_-]{3,32}$`. `discount_code` may be omitted, `null` or `""` for no discount. `enc_metadata` is the encrypted transaction log (product, quantity and discount of every item); the server stores it as is and never reads it. Topup and Transact answers carry the evaluation time in a `Server-Timing` header.

Error codes:

| Status | `error` | When |
|---|---|---|
| 400 | `invalid_json` | Wrong content type, malformed JSON, unknown or missing field, invalid `user_id` |
| 400 | `invalid_cart` | Batch only: no items, more than 16, or a product twice |
| 400 | `invalid_payload` | Empty or invalid Base64, or bytes that are not a valid key or ciphertext |
| 400 | `context_mismatch` | Profile not allowed, or ciphertext of another profile, wrong scale or not fresh |
| 400 | `secret_key_rejected` | A field holds secret key material |
| 400 | `evaluation_failed` | The library refused the computation |
| 404 | `account_not_found`, `product_not_found`, `discount_not_found`, `not_found` | Unknown account, product, discount or endpoint |
| 405 | `method_not_allowed` | Wrong HTTP method |
| 409 | `account_exists` | The account is already activated |
| 413 | `payload_too_large` | Body larger than `MAX_BODY_BYTES` |
| 500 | `internal_error` | Unexpected failure (details are only logged) |

Try the plain endpoints (encrypted ones need keys, see the Go quickstart in section 8):
```bash
curl http://localhost:8000/healthz
curl http://localhost:8000/catalog
curl http://localhost:8000/accounts/nobody/balance   # 404 account_not_found
```

## 7. Reproducing the tests

Run from the repository root. `make` targets need Linux or WSL; on Windows `scripts/run_all_tests.ps1` runs the same suite (add `-SkipUI` to skip the GUI tests).

| Command | What it runs |
|---|---|
| `make test` | Go unit and API tests (crypto core, codec, store, handlers, the Transact suite E1-E12 on both profiles). Takes about 10-15 minutes with the race detector. |
| `make test-wasm` | The browser crypto bridge compiled to WebAssembly, executed in Node |
| `make test-e2e` | **U01-U14 and the transaction chains on both profiles** against the real server process (see below) |
| `make test-web` | Vitest: GUI helpers, key store, worker handlers, key fixtures, the real WASM bridge |
| `make test-ui` | Playwright GUI flows against a real server and a production web build; screenshots go to `report/figures/gui` and `tests/results/screenshots` |
| `make test-all` | Everything above, in order |

End-to-end scenarios (`tests/e2e`, data in `tests/data`):

| ID | Scenario |
|---|---|
| U01 | Activation and zero starting balance |
| U02 | Persistence: restart server and client, keys re-imported, balance and history intact |
| U03 | Isolation between users (another user's key cannot decrypt) |
| U04 | Repeated top-ups |
| U05 | Transactions and history, with metadata |
| U06 | Insufficient balance (accepted, balance goes negative) |
| U07 | Multiplication depth limit |
| U08 | Invalid payloads (malformed, wrong context, secret key, modified ciphertext) |
| U09 | Relinearization key of another account |
| U10 | Unknown account |
| U11 | Value bound (silent overflow limit) |
| U12 | Concurrent requests |
| U13, U14 | Batched cart purchases and cart sizes |
| chains | At least five consecutive transaction chains per profile, compared with an exact reference (`math/big`) after every balance change |

Useful variations:
```bash
E2E_PROFILES=p1 make test-e2e                       # one profile only
go test -tags e2e -count=1 -run U07 -v ./tests/e2e/ # one scenario
go test -run TestTransactSuite -v ./internal/server/handlers/   # E1-E12
E2E_SERVER_URL=http://localhost:8000 make test-e2e  # against a running server (U02 is skipped)
```

Where the results are written:
- `tests/results/RESULTS.md`, `results.json`: one row per scenario and profile, with expected value, actual value and absolute and relative error. Money tolerance is 0.01.
- `tests/results/chains.csv`, `chains_totals.csv`, `batch.csv`: error after every step of every chain.
- `tests/results/samples/`: example requests and responses; `tests/results/server_access.log`: server log (it never contains bodies).
- `tests/results/cross-decryption.md`: every user tries to decrypt every ciphertext (`cd web && npm run results:cross-decryption`).

Benchmarks (median and P95 of 30 runs after 5 warm-ups, both profiles, native and WebAssembly):
```bash
make bench                                  # writes bench/results/raw/*.csv and bench/results/summary.md
go run ./cmd/bench -report                  # only rebuild the summary from the raw data
go run ./cmd/bench -batch-only              # only the batch (SIMD) vs single purchase comparison
```
The machine used is described in `bench/ENVIRONMENT.md` and in the summary.

Key fixtures: `tests/fixtures/keys/` holds **TEST ONLY** key bundles used by the web tests (see the README in that folder; never use them for a real account). Regenerate them with `cd web && npm run fixtures:keys -- p1`.

CI runs lint, the Go and web tests, a Docker build with a smoke test, a quick end-to-end run (`p1`, against the container), security scans and the compliance rules on every push and pull request.

## 8. Documentation

**API reference (public, no login): https://filbertengyo.github.io/sisterpedia/** (GitHub Pages, built from `main`)

| Section | Contents | Source |
|---|---|---|
| [REST API](https://filbertengyo.github.io/sisterpedia/api/) | every endpoint: fields, types, request and response examples, error codes | [`docs/openapi.yaml`](docs/openapi.yaml) |
| [Go packages](https://filbertengyo.github.io/sisterpedia/go-packages/) | `ckks`, `codec`, `contract`, `monoclock`, `util`; every exported function with a runnable example | doc comments and `Example` tests in `pkg/` |
| [Quickstart](https://filbertengyo.github.io/sisterpedia/guides/quickstart/) | one Go program: activate, top up, buy one product and a cart, read the history | `apidocs/src/content/docs/` |

Tools used: [OpenAPI 3](https://spec.openapis.org/oas/latest.html) (hand-written `docs/openapi.yaml`), [Astro Starlight](https://starlight.astro.build/) (the site in `apidocs/`), [starlight-openapi](https://github.com/HiDeoo/starlight-openapi) (renders the REST reference), [doc2go](https://github.com/abhinav/doc2go) (Go package reference from `pkg/`) and GitHub Pages (hosting). Run it locally with `make apidocs-dev` (http://localhost:4321) or build it with `make apidocs`. The Go examples are checked by `make test`, and the site is deployed by `.github/workflows/apidocs.yml` on every push to `main` that touches `docs/`, `pkg/`, `config/` or `apidocs/`.

## 9. Repository layout

| Path | Purpose |
|---|---|
| `cmd/server`, `cmd/bench` | server and benchmark binaries |
| `cmd/wasm` | browser crypto bridge (`GOOS=js GOARCH=wasm`) |
| `internal/server` | server code: handlers, evaluator, store, catalog, config |
| `pkg/ckks`, `pkg/codec`, `pkg/contract` | CKKS wrapper, Base64 serialization, encrypted transaction log (shared by server and WebAssembly) |
| `internal/shopclient`, `internal/apiclient` | native Go client used by the end-to-end tests and the benchmark |
| `web/` | Next.js GUI, crypto worker, key store |
| `config/` | CKKS parameter profiles |
| `data/` | product catalog and discount rules |
| `deploy/` | Dockerfile of the server and the test compose file |
| `tests/`, `bench/` | end-to-end tests with their data and results, benchmarks and raw data |
| `docs/` | OpenAPI contract and the report (PDF) |
| `apidocs/` | public documentation site |
| `report/` | figures for the report |

## 10. Security rules

- No secret key or `.env` in the repository (only the TEST ONLY fixtures in `tests/fixtures/keys/`). The secret key never leaves the browser.
- Server code never references `SecretKey` or `Decryptor`; there is no decryption endpoint. CI fails if it does.
- Balance, amounts, quantities and totals appear only as ciphertext in requests, responses, the database and logs.
- CKKS parameters live in `config/`, not in code.
