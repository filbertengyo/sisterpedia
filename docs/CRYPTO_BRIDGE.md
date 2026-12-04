# Browser Crypto Bridge (v1)

Status: **stable**. No further changes planned.

All cryptography on the user's side runs **in the browser**: Lattigo (CKKS) compiled to WebAssembly (`cmd/wasm`, `GOOS=js GOARCH=wasm`) and executed inside a **Web Worker**. The same `pkg/ckks` and `pkg/codec` packages are used natively by the server, so serialized keys and ciphertexts are byte-compatible.

```
GUI (React)  ->  crypto worker (TS) -> WASM bridge (Go, Lattigo)
                      |
                      +-> IndexedDB keystore (secret key lives here, never leaves the browser)
                      +-> fetch -> server REST API (ciphertext only)
```

## Layers
| Layer | Location | Responsibility |
|---|---|---|
| WASM bridge | `cmd/wasm` (Go) | pure crypto functions, no I/O, no storage, no network |
| Crypto worker | `web/lib/crypto/worker/` | loads WASM, owns the keystore, every operation that touches keys |
| Shop module | `web/lib/crypto/shop/` (main thread) | public API: validates input, talks to the server, proxies key operations to the worker via `postMessage` |
| GUI | `web/app`, `web/components` | calls the shop module only; never touches keys or raw WASM |

## 1. WASM bridge (global `sisterpedia`, called from the worker)
Every function is synchronous and returns `{ "ok": true, "value": ... }` or `{ "ok": false, "error": { "code": "...", "message": "..." } }`. A Go panic is recovered and returned as `internal_error`.

| Function | Arguments | `value` |
|---|---|---|
| `profiles()` | - | `[{name, logN, maxLevel, slots, logDefaultScale, logQP, maxValue, maxCartItems}]` |
| `genKeys(profile)` | `"p1"\|"p2"` | `ref` |
| `saveKeyset(ref)` | `ref` | `{profile, sk, pk, rlk, gks}` |
| `loadKeyset(keyset)` | `{profile, sk, pk, rlk, gks}` | `ref` |
| `validateKeyset(keyset)` | `{profile, sk, pk, rlk, gks}` | `bool` |
| `exportPublic(ref)` | `ref` | `{profile, pk, rlk, gks}` |
| `encryptScalar(ref, x)` | `ref`, `number` | `ciphertext` (b64) |
| `encryptVector(ref, values)` | `ref`, `number[]` (at most `slots` finite values) | `ciphertext` (b64) |
| `encryptTransaction(ref, {items: [{pid, qty, dsc}, ...]})` | `ref`, at least one item | `ciphertext` (b64) |
| `decryptScalar(ref, ciphertext)` | `ref`, `ciphertext` | `number` (slot 0, raw) |
| `decryptVector(ref, ciphertext, n)` | `ref`, `ciphertext`, `int` | `number[]` (first `n` slots) |
| `decryptTransaction(ref, ciphertext)` | `ref`, `ciphertext` | `{items: [{productId, quantity, discountId}, ...], warning}` |
| `ciphertextInfo(ciphertext)` | `ciphertext` | `{level, log2Scale, bytes}` |
| `version()` | - | build/library version string |

Note: The keyset objects' fields should mostly be treated as opaque with the profile field used to store the profile's name

Error codes: `invalid_payload` (bad Base64 or unloadable binary), `params_mismatch`, `keys_mismatch`, `value_out_of_range`, `unknown_profile`, `internal_error`.

Rules: no secret material in error messages; no logging of arguments; limit accepted Base64 size per call. Array and object arguments are checked before decoding: a non-finite number anywhere (`NaN`, `±Infinity`) is `value_out_of_range`, and a `null`, `undefined` or missing array element is `invalid_payload`, instead of being turned into `0` as `JSON.stringify` would.

The crypto worker (`WorkerApi` in `web/lib/crypto/protocol.ts`) exposes these by `user_id` instead of `ref`: `encryptScalar(userId, x)`, `encryptVector(userId, values)`, `encryptTransaction(userId, {items})`, `decryptScalar`, `decryptTransaction`, plus key management (`createKeys`, `deleteKeys`, `exportKeys`, `importKeys`, `listUsers`, `profiles`) and the cart kept with the keys (`getCart`, `saveCart`).

## 2. Shop module (`web/lib/crypto/shop/`, main thread)
The GUI imports this async API directly. It calls the server itself (ciphertext only) and sends every operation that needs keys to the crypto worker (`worker/`) by `user_id` through a `postMessage` proxy, so secret keys never reach the main thread. Result shapes keep the fields the GUI needs: the decrypted value **and** a ciphertext preview to display side by side.

```ts
interface CipherView {
  preview: string; // first 60 b64 chars + "..."
  bytes: number; // binary size
}

interface BalanceView {
  user_id: string;
  balance: number;
  balance_raw: number;
  negative: boolean;
  enc_balance: CipherView;
}
interface TransactResult extends BalanceView {
  transaction_id: string;
  total: number;
  total_raw: number;
  enc_total: CipherView;
  warnings: ("insufficient_balance")[];
}
interface HistoryLine {
  product_id: string;
  quantity: number;
  discount_code: string;
}
interface HistoryItem {
  transaction_id: string;
  created_at: string;
  lines: HistoryLine[];
  total: number;
  total_raw: number;
  enc_total: CipherView;
  enc_metadata: CipherView;
  warning: "metadata_uncertain" | null;
}

init(): Promise<void>

getConfig(): Promise<{
  profiles: string[];
  default_profile: string;
  max_value: number;
  tolerance: number;
  profile_info: ProfileInfo[]; // bridge profiles(): name, logN, maxLevel, slots, logDefaultScale, logQP, maxValue
  bridge_version: string;
}>

listUsers(): Promise<{
  user_id: string;
  profile: string;
}[]>

getCatalog(): Promise<Catalog> // proxies server GET /catalog

activate(userId: string, profile: string): Promise<BalanceView & {
  status: "activated";
  profile: string;
  artifact_bytes: {
    public_key: number;
    relin_key: number;
    galois_keys: number // all keys together
  }
}>

getBalance(userId: string): Promise<BalanceView>

topup(userId: string, amount: number): Promise<BalanceView>

transact({
  userId: string,
  productId: string,
  quantity: number,
  discountCode?: string
}): Promise<TransactResult>

transactBatch({
  userId: string,
  items: { productId: string; quantity: number; discountCode?: string }[] // the cart, in slot order
}): Promise<TransactResult>

getHistory(userId: string): Promise<HistoryItem[]>

exportKeys(userId: string): Promise<Blob> // zip, CONTAINS THE SECRET KEY

deleteLocalKeys(userId: string): Promise<void> // removes the keys from this browser, with the user's cart

getCart(userId: string): Promise<CartLine[]> // the cart stored with the user's keys
saveCart(userId: string, lines: CartLine[]): Promise<CartLine[]> // replaces it (checked by the worker)

onExchange(listener: (e: Exchange) => void): () => void // every request to the server (method, path, status, ms, byte sizes, Server-Timing eval ms, bodies)
onRpc(listener: (c: {method: string; ms: number}) => void): () => void // duration of every call into the crypto worker

importKeys(userId: string, file: File): Promise<{
  status: "imported";
  profile: string;
}>
```
Errors are thrown as `ShopError{ code, message }`. Codes: `invalid_input`, `value_out_of_range`, `keys_not_found`, `keys_corrupt`, `keys_mismatch`, `user_exists_locally`, plus codes forwarded from the server (`account_not_found`, `account_exists`, `product_not_found`, `discount_not_found`, `evaluation_failed`, `invalid_payload`, `invalid_json`, `context_mismatch`, `secret_key_rejected`, `payload_too_large`), and `server_unreachable`.

Behavior:
- `activate`: generate keys -> validate -> store in IndexedDB -> encrypt `0` -> `POST /accounts`. If the server rejects, delete the new local keys.
- `topup` / `transact`: validate input (`amount > 0`, integer `quantity >= 1`, `|value| <= max_value`) -> encrypt -> server -> decrypt the returned ciphertexts.
- `transact` sends `product_id`/`discount_code` in the clear and `enc_quantity` + `enc_metadata` as ciphertext, where `enc_metadata` is the encrypted transaction log of `pkg/contract` holding the order's items (`API_CONTRACT.md`).
- `transactBatch`: validate the cart (1..`maxCartItems` of the user's profile, each product once, every line like `transact`, subtotal `Σ price × quantity <= max_value`) -> `encryptVector` of the quantities (slot i = item i) + one transaction log of every item -> `POST /accounts/{id}/transactions/batch` -> decrypt slot 0 of the total and the balance. A bad cart is refused (`invalid_input`, `product_not_found`, ... with an `items[i]: ` prefix) before anything is encrypted or sent.
- Both report one `transact` operation with every line (`onOperation`); the audit reference adds the exact bill of each line, keeps the lines in the ledger and compares them with the decrypted history. Ledgers saved before (one product per transaction) are read as one-line purchases.
- `getHistory`: decrypt each transaction log into its item lines (`lines`); `warning = "metadata_uncertain"` if a slot is more than 0.25 from an integer.
- Rounded display: `balance`/`total` rounded to 2 decimals; `*_raw` is the raw decrypted CKKS value.
- `max_value` default 500000 (silent overflow beyond that, see `PARAMS.md`).

## 3. Keystore (IndexedDB, `web/lib/crypto/worker/keystore.ts`)
- DB `sisterpedia-keys`, object store `users`, key `user_id` (`^[a-z0-9_-]{3,32}$`), record `{user_id, keyset: {profile, sk, pk, rlk, gks}, created_at, cart?}`.
- `cart` is the user's shopping cart (`[{productId, quantity, discountCode?}]`, one line per product, at most `maxCartItems` of the profile), kept in the same record so **deleting the user's keys deletes the cart**. The worker checks every cart before saving it (`saveCart`) and replaces it in one read-write transaction, so saving never recreates a deleted record; a damaged stored cart is read back without its bad lines. The cart is not part of the export bundle: an imported account starts with an empty cart.
- **Only the worker reads/writes this store.** The main thread never receives `secret_key` except as the blob returned by `exportKeys`.
- Export/import bundle (format version 2) = zip with `metadata.json`, `secret.key`, `public.key`, `relin.key` and `galois-0.key` … `galois-(n-1).key`. Import validates names (the Galois files must be numbered without gaps), size (max 48 MiB; a p2 bundle is about 28 MB), then `validateKeys` before saving. Zip-slip is prevented by accepting only these names. Version 1 bundles (without Galois keys) are rejected.
- Browser data loss (clearing site data) loses the secret key: the GUI must warn and offer export.

## 4. Security notes specific to the browser
- XSS is the main threat to the secret key: strict **Content-Security-Policy** (no inline scripts, no third-party scripts, see 4.1), `Cross-Origin-Opener-Policy`/`X-Content-Type-Options`, dependencies pinned.
- The secret key is never sent over the network; the server must still reject any payload that contains one.
- WASM binary is served same-origin (`/crypto.wasm`, `/wasm_exec.js`), versioned with the build; `wasm_exec.js` must come from the same Go version that built the WASM.
- Heavy operations (keygen, relin key, p2) run in the worker so the UI does not freeze.

### 4.1 Content-Security-Policy
Set per request by `web/proxy.ts` (policy built in `web/lib/csp.ts`), in production builds only (`next dev` sends none: it needs `eval` and hot reload). Every response gets a fresh nonce: pages, `_next/static` chunks (so the crypto worker runs under the same policy), `/crypto.wasm` and `/wasm_exec.js`.

```
default-src 'self'; script-src 'self' 'nonce-<per response>' 'wasm-unsafe-eval'; script-src-attr 'none';
worker-src 'self'; connect-src 'self' <server origin>; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline';
font-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'
```

| Directive | Why |
|---|---|
| `script-src 'self' 'nonce-…'` | Same-origin scripts, plus inline scripts carrying the response's nonce. No `'unsafe-inline'`: an injected inline script is blocked. |
| no `'strict-dynamic'`, no other hosts | Third-party scripts are blocked, even when a trusted script tries to load one. |
| `'wasm-unsafe-eval'` | Needed to compile the WASM bridge. It allows compiling any module the page's code hands to `WebAssembly`; CSP cannot pin which one. |
| `script-src-attr 'none'` | Inline event handlers (`onclick="…"`) are blocked. |
| `worker-src 'self'` | The crypto worker is a same-origin script; no `blob:` workers. |
| `connect-src 'self' <server origin>` | `fetch` only reaches this origin and the REST server, so injected code cannot send data elsewhere (and cannot fetch a foreign `.wasm`). The server origin comes from `NEXT_PUBLIC_SERVER_API` **at build time**: an image built for one server address blocks any other. |
| `style-src 'unsafe-inline'` | React `style={…}` attributes. Scripts only are nonce-protected. |

How the nonce reaches the scripts: the proxy also puts the policy on the **request**; Next.js reads the nonce from it while rendering and adds `nonce="…"` to every `<script>` it emits (its inline bootstrap and hydration scripts, and the chunk tags). This only works for pages rendered per request, so:
- `web/app/layout.tsx` calls `await connection()`: every page is rendered on the server **per request** (still server-side rendering, hydrated on the client), not prerendered at build time.
- `cacheComponents` / `partialPrefetching` must stay off (not set in `web/next.config.ts`): prerendered shells cannot carry a per-request nonce.

`web/next.config.ts` still sets the static headers (`X-Content-Type-Options`, `Referrer-Policy`, `Cross-Origin-Opener-Policy`, `X-Frame-Options`), in dev too. `web/e2e/csp.spec.ts` checks the header, that every served `<script>` carries the nonce, that injected inline scripts, inline handlers and third-party scripts are blocked in a real browser, and that the app runs without any CSP violation.

## 5. Measured feasibility (spike, Lattigo v6.2.0, median of 5, WASM run under Node)
| | p1 native | p1 WASM | p2 native | p2 WASM |
|---|---|---|---|---|
| keygen (sk+pk) | 3.3 ms | 5.4 ms | 7.2 ms | 13 ms |
| relin key | 5.6 ms | 12 ms | 21 ms | 40 ms |
| encrypt | 3.9 ms | 9.7 ms | 9.0 ms | 30 ms |
| 2x mul+relin+rescale | 6.6 ms | 17 ms | 20 ms | 54 ms |
| decrypt | 0.4 ms | 0.95 ms | 7.7 ms | 32 ms |
Artifact sizes (binary): pk 512 / 1280 KiB, relin key 1536 / 5120 KiB, each of the 4 Galois keys 1536 / 5120 KiB, ciphertext 384 / 1024 KiB (p1 / p2). WASM binary 12 MB raw, about 2.9 MB gzip. Max error vs reference (12500 x 2 x 0.9 = 22500): 8.5e-5 (p1), 1.4e-4 (p2). Not yet measured in a real browser.

## 6. Wire format notes
- `public_key`, `relin_key` and each element of `galois_keys` sent to the server are the raw library serialization (Base64) of the public key, the relinearization key and the rotation keys; `POST /accounts` also carries the profile **name** (`p1`, `p2`), not serialized parameters.
- Every ciphertext (`enc_*`) is the `ckks.Ciphertext` envelope (profile name + library serialization). The server refuses a ciphertext of another profile (`context_mismatch`), one that is not at the default scale (`context_mismatch`), and any blob shaped like a secret key (`secret_key_rejected`).
- Before a blob reaches the library's deserializer, `pkg/ckks/shape.go` checks that it has exactly the binary structure of an object of that kind for the profile. Lattigo allocates slices from lengths it reads in the input, so this prevents a small payload from forcing a huge allocation.
- `enc_metadata` is the encrypted transaction log of `pkg/contract`: every item of the order (product ID, quantity, discount code) in one ciphertext. Decryption flags `metadata_uncertain` when a decrypted slot is more than 0.25 from an integer.
