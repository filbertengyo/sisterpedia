# Cross-decryption results

Generated 2026-12-01T22:08:02.222Z by `web/scripts/cross-decryption.mjs` with sisterpedia-wasm dev (lattigo v6.2.0, go1.27.3-X:nodwarf5).

Each user encrypts a scalar and a transaction log with their own freshly
generated keys; every user then tries to decrypt every ciphertext. A
ciphertext counts as recovered when a scalar decrypts to within
1 of the plaintext, or a transaction log decrypts to the
same product, quantity and discount.

**Isolation holds: yes** — every ciphertext is recovered by its owner and by nobody else.

Users: alice (p1, value 111.5), bob (p1, value 222.25), carol (p2, value 333.75).

## Scalars

CKKS does not detect a wrong key: decrypting with another user's key of the
same profile succeeds and yields noise. Across profiles the bridge rejects the
ciphertext before decrypting.

| ciphertext of ↓ / decrypted by → | alice | bob | carol |
|---|---|---|---|
| alice (p1) | **111.500** (err 1.5e-9) | 2.65369e+30 — not recovered | rejected (`params_mismatch`) |
| bob (p1) | -5.92014e+30 — not recovered | **222.250** (err 2.2e-11) | rejected (`params_mismatch`) |
| carol (p2) | rejected (`params_mismatch`) | rejected (`params_mismatch`) | **333.750** (err 4.4e-9) |

## Transaction logs

The log's header (magic number and length) does not survive a wrong key, so
foreign logs are rejected instead of returning noise.

| ciphertext of ↓ / decrypted by → | alice | bob | carol |
|---|---|---|---|
| alice (p1) | **P001 × 3 / COMBO** | rejected (`invalid_payload`) | rejected (`params_mismatch`) |
| bob (p1) | rejected (`invalid_payload`) | **P002 × 1 / NONE** | rejected (`params_mismatch`) |
| carol (p2) | rejected (`params_mismatch`) | rejected (`params_mismatch`) | **P003 × 7 / DISC10** |
