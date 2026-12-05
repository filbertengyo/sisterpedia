# Sisterpedia - FHE (CKKS) Online Shop

[![CI](https://github.com/filbertengyo/sisterpedia/actions/workflows/ci.yml/badge.svg?branch=main)](https://github.com/filbertengyo/sisterpedia/actions/workflows/ci.yml)
[![Docker](https://github.com/filbertengyo/sisterpedia/actions/workflows/docker.yml/badge.svg?branch=main)](https://github.com/filbertengyo/sisterpedia/actions/workflows/docker.yml)
[![Security](https://github.com/filbertengyo/sisterpedia/actions/workflows/security.yml/badge.svg?branch=main)](https://github.com/filbertengyo/sisterpedia/actions/workflows/security.yml)

Final project for IF4020 Cryptography (2026/2027): a simple online shop where balances, top-ups, quantities and bills stay **encrypted** end to end. The server computes the bill and updates the balance directly on ciphertexts using the CKKS homomorphic encryption scheme; decryption only ever happens in the user's browser.

Five services: **Activate**, **CheckBalance**, **Topup**, **Transact**, **GetTransact**. Transact also takes a whole cart (up to 16 products) in one request, billed with CKKS SIMD slots and rotations ([`docs/EVAL_FLOW.md`](docs/EVAL_FLOW.md)); in the GUI every purchase goes through the cart.

> Status: all five services work end to end (browser crypto, server, GUI). Unit, end-to-end (U01-U14 + transaction chains, both profiles) and GUI tests pass; remaining work is tracked in the GitHub issues (epic #16).

## Architecture

```
browser (Next.js GUI + Web Worker running Lattigo as WebAssembly, keys in IndexedDB)
   |  ciphertext only (CORS)
   v
server (Go + SQLite :8000)  - public keys + ciphertexts, never a secret key
```

- **web** (`web/`) - Next.js GUI, also serves the WebAssembly crypto bundle (`crypto.wasm`).
- **browser crypto** (`cmd/wasm` + `web/lib/crypto`) - key generation, encode/encrypt, decrypt/decode inside a Web Worker. The secret key lives only in the browser (IndexedDB) and is never sent anywhere. No local service to install. See [`docs/CRYPTO_BRIDGE.md`](docs/CRYPTO_BRIDGE.md).
- **server** (`cmd/server`) - REST API and persistent storage. Holds public keys and ciphertexts; never a secret key.
- The same `pkg/ckks` / `pkg/codec` code is compiled natively for the server and to WebAssembly for the browser, so serialized keys and ciphertexts are compatible.

FHE library: [Lattigo](https://github.com/tuneinsight/lattigo) v6 (Go, CKKS, built-in NTT). Parameters: `config/profiles.yaml`, explained in `docs/PARAMS.md`.

## Quick start

```bash
cp .env.example .env        # optional, defaults work
docker compose up --build   # GUI http://localhost:3000, server :8000
docker compose down         # stop; accounts are kept in the server_data volume
docker compose down -v      # stop and reset all server data
```

A reset does not remove the keys stored in the browser; delete them from the GUI or clear the site data.

### Releases
Pushing a tag `v*` runs `.github/workflows/release.yml`: tests, then a GitHub Release with the server
binaries (linux and windows, amd64) and any PDF in `report/`. A tag containing `-` (e.g. `v1.0.0-rc1`)
is marked as a pre-release.

Local development (Linux/WSL for Go):
```bash
make test     # go test (with -race when gcc is available)
make lint     # golangci-lint
make wasm     # build web/public/crypto.wasm (GOOS=js GOARCH=wasm)
make test-e2e   # U01-U14 + transaction chains against the real server (writes tests/results)
make test-web   # vitest, including the real WASM bridge
make bench      # benchmarks of Table 2.7 and batch vs single purchase (writes bench/results)
go run ./cmd/bench -batch-only   # only the batch (SIMD) vs single comparison, other results kept
make run-server
make web-dev  # builds the wasm bundle, then next dev
make apidocs-dev  # API reference site on http://localhost:4321
```

## Repository layout

| Path | Purpose |
|---|---|
| `cmd/server`, `cmd/bench` | binaries |
| `cmd/wasm` | browser crypto bridge (GOOS=js GOARCH=wasm) |
| `internal/server` | server application code |
| `pkg/ckks`, `pkg/codec`, `pkg/contract` | CKKS wrapper, Base64 serialization and the encrypted transaction log (shared by server and WASM) |
| `internal/shopclient`, `internal/apiclient` | native Go client used by the end-to-end tests and the benchmark |
| `web/` | Next.js GUI, crypto worker, keystore |
| `config/` | CKKS parameter profiles |
| `data/` | product catalog and discount rules |
| `deploy/` | Dockerfiles |
| `tests/`, `bench/` | end-to-end tests, benchmarks, results |
| `docs/` | API contracts, parameters, conventions |
| `apidocs/` | hosted documentation site (Astro Starlight): REST and Go reference, guides |
| `report/` | report figures |

## Documentation

### API reference
**https://filbertengyo.github.io/sisterpedia/** (GitHub Pages; built from `main`)

| Section | Contents | Source |
|---|---|---|
| [REST API](https://filbertengyo.github.io/sisterpedia/api/) | every endpoint: fields, request and response examples, error codes | [`docs/openapi.yaml`](docs/openapi.yaml) |
| [Go packages](https://filbertengyo.github.io/sisterpedia/go-packages/) | `ckks`, `codec`, `contract`, `monoclock`, `util`; every exported function with a runnable example | doc comments and `Example` tests in `pkg/` |
| [Quickstart](https://filbertengyo.github.io/sisterpedia/guides/quickstart/) | one Go program: activate, top up, buy one product and a cart, read the history | `apidocs/src/content/docs/` |

Tools used:
- [OpenAPI 3](https://spec.openapis.org/oas/latest.html) - `docs/openapi.yaml` is the hand-written description of the REST API
- [Astro Starlight](https://starlight.astro.build/) - static documentation site in `apidocs/`
- [starlight-openapi](https://github.com/HiDeoo/starlight-openapi) - renders the REST reference from `docs/openapi.yaml`
- [doc2go](https://github.com/abhinav/doc2go) - generates the Go package reference from the source of `pkg/`
- GitHub Pages - public hosting, no login needed

Run it locally (needs Go and Node 24):
```bash
make apidocs-dev   # http://localhost:4321, reloads on edits to docs/openapi.yaml and the guides
make apidocs       # static build in apidocs/dist
```
Changes to Go doc comments or examples show up after restarting the dev server. The examples are
checked by `make test`, so a wrong `// Output:` fails CI. The site is deployed by
`.github/workflows/apidocs.yml` on every push to `main` that touches `docs/`, `pkg/`, `config/` or `apidocs/`.

### Design documents
- [`docs/API_CONTRACT.md`](docs/API_CONTRACT.md) - server REST API
- [`docs/CRYPTO_BRIDGE.md`](docs/CRYPTO_BRIDGE.md) - browser crypto bridge (WASM), shop module and keystore
- [`docs/PARAMS.md`](docs/PARAMS.md) - CKKS parameter profiles
- [`docs/EVAL_FLOW.md`](docs/EVAL_FLOW.md) - level and scale of every step of the homomorphic evaluation
- [`docs/CONTRIBUTING.md`](docs/CONTRIBUTING.md) - workflow and conventions

## Security rules (non-negotiable)
- No secret keys or `.env` in the repository (only the TEST ONLY fixtures in `tests/fixtures/keys/`). The secret key never leaves the browser.
- Server code never references `SecretKey` or `Decryptor`; there is no decryption endpoint.
- Balance, amounts, quantities and totals appear only as ciphertext in requests, responses, database and logs.
- CKKS parameters live in `config/`, not in code.

The full README (tech stack versions, GUI usage, how to reproduce tests and benchmarks) is completed in the final phase.
