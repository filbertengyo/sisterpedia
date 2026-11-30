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
Commited overflow limit testing is truncated to avoid time limits on ci pipeline.
