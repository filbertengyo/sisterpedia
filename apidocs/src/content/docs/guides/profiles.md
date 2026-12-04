---
title: CKKS profiles and limits
description: Parameter sets, value limits, precision and payload sizes.
---

Every key and ciphertext belongs to one **profile**, a named CKKS parameter set
from `config/profiles.yaml`. The server accepts the profiles listed in
`ALLOWED_PROFILES` (default `p1,p2`), and an account keeps the profile it was
activated with.

| Profile | LogN | Slots | LogQ | LogP | Scale | Max level | Use |
|---|---|---|---|---|---|---|---|
| `p1` | 13 | 4096 | [60, 40, 40] | [61] | 2^40 | 2 | Main profile: exactly the two multiplications a purchase needs |
| `p2` | 14 | 8192 | [60, 40, 40, 40] | [61] | 2^40 | 3 | Comparison profile: one spare level |

The **level** is how many multiplications a ciphertext can still take. A purchase
uses two (`quantity × price`, then `× (1 − percent)`), so `enc_quantity` must be
fresh (at the top level).

## Value limits

At level 0, a value must satisfy `|value| × 2^40 < q0 / 2`. With a 60-bit `q0`,
that is about **5.2 × 10^5**. Larger values overflow **without an error** and
decrypt to garbage. Clients should refuse top-ups and purchases above 500 000.

## Precision

CKKS is approximate. Decrypted money values are accurate to better than `1e-2`;
the measured error is about `1.4e-4` for `12500 × 2 × 0.9`. Round the result when
you expect an integer.

Purchase metadata (the transaction log of `pkg/contract`: the order's items,
each a product ID, quantity and discount code) is recovered by rounding every
slot. `DecryptTransactionLog` sets `IsNoisy` when a slot is more than 0.25 from
an integer (show a warning that the metadata is uncertain) and fails above 0.4.

## Payload sizes (Base64)

| Item | `p1` | `p2` |
|---|---|---|
| Ciphertext (`enc_*`, fresh) | ~513 KiB | ~1.3 MiB |
| `public_key` | ~683 KiB | ~1.7 MiB |
| `relin_key` | ~2.0 MiB | ~6.7 MiB |
| `galois_keys` (4 keys, each the size of `relin_key`) | ~8.0 MiB | ~26.7 MiB |
| `POST /accounts` body | ~11.2 MiB | ~36.3 MiB |

The default body limit (`MAX_BODY_BYTES`) is 48 MiB.
