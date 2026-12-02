# CKKS

## Library
Using Lattigo v6.2.0. Documentation [here](https://pkg.go.dev/github.com/tuneinsight/lattigo/v6).

## API Behaviour
Lattigo has explicit relinearization and rescaling but the ckks implementation does it automatically

## Profil
| Profil | LogN | Slot (N/2) | LogQ | LogP | LogDefaultScale | Level maks | Kegunaan |
|---|---|---|---|---|---|---|---|
| `p1` | 13 | 4096 | [60, 40, 40] | [61] | 40 | 2 | profil utama (tepat 2 perkalian) |
| `p2` | 14 | 8192 | [60, 40, 40, 40] | [61] | 40 | 3 | profil pembanding (1 level cadangan) |

## Level
| Langkah | Level hasil |
|---|---|
| ciphertext segar (`c_q`, `c_p`, `c_d`, `c_k`, `c_b`) | L |
| `c_u = c_p (x) c_q` | L-1 |
| `c_v = c_u (x) c_d` | L-2 |
| `c_t = c_v (-) c_k`, `c_b' = c_b (-) c_t` | L-2 |
Setelah transaksi pertama saldo tetap di level L-2;

## Limits
p1 has a limit of ~2.000.000.000 before overflowing.
p2 has a limit of ~300.000.000.000 before overflowing.
Both profiles are tested to have an error no more than 0.2 after 20 transactions starting from a starting balance of ~500.000.000.

## Scale handling (why `EncryptScalarForMul` exists)
The primes of the modulus chain are close to, but not exactly, 2^40 (p1: 2^40 - 1.3e-7 and 2^40 + 2.7e-7, relative). After `MulFull` + rescale a product therefore has scale 2^39.99999942 on p1, not 2^40. Subtracting such a bill from a balance that is at the exact default scale mixes two slightly different scales, and the error then grows with the size of the balance (measured: 0.009 on a balance of 60 000, and up to about 0.1 on balances near 10^5 after a few transactions, above the 0.01 tolerance of the end-to-end tests).

The server avoids this in `internal/server/transact`: each constant that is multiplied (`p`, then `1 - d`) is encrypted with `ServerCrypto.EncryptScalarForMul`, at the level of the ciphertext it multiplies and with the scale of the prime that the following rescale divides by. The product then comes back at exactly the default scale (`Ciphertext.HasDefaultScale`), the final subtraction is exact in scale, and the measured error drops to 1e-5 .. 1e-3. `Evaluator` itself is unchanged; the server also refuses any client ciphertext that is not at the default scale.

## Value limits, corrected
- The limit of about 2 000 000 000 (p1) applies to a **scalar in slot 0**, whose value is spread over many coefficients. Measured: correct at 1e9, wrong at 3e9 on p1.
- For a ciphertext whose slots are all filled the limit is about 5.2e5 (`q0 / 2 / 2^40`), see `PARAMS.md`. The browser and `shopclient` refuse values above 500 000.
- On p2 a balance sits at level 1 after a transaction (modulus about 100 bits), so it stays correct far above 3e11 (checked up to 2.9e11).
- `TestP1OverflowLimit` / `TestP2OverflowLimit` start from a balance that is already above both limits, so their loop never runs and they cannot fail. The numbers above come from direct probes, not from those tests.
