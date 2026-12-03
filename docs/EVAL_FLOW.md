# Alur Evaluasi Homomorfik (B3.4)

Dokumen ini menjelaskan apa yang terjadi pada **level** dan **skala** ciphertext di setiap langkah evaluasi server. Kode: `internal/server/transact/transact.go` (alur) dan `pkg/ckks/evaluator.go` (operasi). Semua angka diamati dengan Lattigo v6.2.0 pada profil `p1` dan `p2`.

Tagihan: `t = (p * q * (1 - d)) - k`, lalu `saldo' = saldo - t`.

## Istilah
- **Level**: banyaknya prima modulus yang masih bisa dipakai. Ciphertext baru berada di level maksimum `L` (p1: 2, p2: 3).
- **Skala**: faktor pengali saat angka riil di-encode. Default-nya 2^40, di bawah ini ditulis sebagai log2.
- **Relinearization**: mengembalikan hasil perkalian dari derajat 2 ke derajat 1, memakai relinearization key (rlk).
- **Rescale**: membagi ciphertext dengan satu prima. Skala turun kembali dan level berkurang 1.
- **Mod-switch** (`DropLevel`): membuang prima tanpa membagi. Level turun, skala tetap.

## Diagram

```mermaid
flowchart TD
    q["c_q = Enc(q) dari klien<br/>level L, 2^40"]
    cp["c_p = Enc(p)<br/>level L, skala q_L"]
    m1["c_u = c_q x c_p<br/>multiply, relinearize, rescale<br/>level L-1, 2^40"]
    cd["c_d = Enc(1-d)<br/>level L-1, skala q_(L-1)"]
    m2["c_v = c_u x c_d<br/>multiply, relinearize, rescale<br/>level L-2, 2^40"]
    ck["c_k = Enc(k)<br/>level L-2, 2^40"]
    t["c_t = c_v - c_k<br/>level L-2, 2^40"]
    b["c_b = saldo tersimpan"]
    al["selaraskan level c_b<br/>(DropLevel, hanya bila c_b masih lebih tinggi)"]
    nb["c_b' = c_b - c_t<br/>level L-2, 2^40"]

    q --> m1
    cp --> m1
    m1 --> m2
    cd --> m2
    m2 --> t
    ck --> t
    b --> al --> nb
    t --> nb
```

Konstanta `p`, `1-d`, dan `k` berasal dari katalog dan dienkripsi server dengan public key milik pengguna. `q_L` berarti prima modulus pada level `L`.

## Transact, langkah per langkah

Level ditulis `sebelum -> sesudah`; skala dalam log2.

### Profil p1 (L = 2)

| # | Langkah | Derajat | Level | log2(skala) sesudah |
|---|---|---|---|---|
| 0 | `c_q` baru dari klien | 1 | 2 | 40.0000000000 |
| 0 | `c_p = Enc(p)` | 1 | 2 | 40.0000003870 |
| 1 | multiply `c_q x c_p` | 2 | 2 -> 2 | 80.0000003870 |
| 2 | relinearize | 1 | 2 -> 2 | 80.0000003870 |
| 3 | rescale -> `c_u` | 1 | 2 -> 1 | 40.0000000000 |
| 4 | `c_d = Enc(1-d)` | 1 | 1 | 39.9999998065 |
| 5 | multiply `c_u x c_d` | 2 | 1 -> 1 | 79.9999998065 |
| 6 | relinearize | 1 | 1 -> 1 | 79.9999998065 |
| 7 | rescale -> `c_v` | 1 | 1 -> 0 | 40.0000000000 |
| 8 | `c_k = Enc(k)` | 1 | 0 | 40.0000000000 |
| 9 | `c_t = c_v - c_k` | 1 | 0 -> 0 | 40.0000000000 |
| 10 | mod-switch saldo (hanya transaksi pertama) | 1 | 2 -> 0 | 40.0000000000 |
| 11 | `c_b' = c_b - c_t` | 1 | 0 -> 0 | 40.0000000000 |

### Profil p2 (L = 3)

| # | Langkah | Derajat | Level | log2(skala) sesudah |
|---|---|---|---|---|
| 0 | `c_q` baru dari klien | 1 | 3 | 40.0000000000 |
| 0 | `c_p = Enc(p)` | 1 | 3 | 39.9999979362 |
| 1 | multiply `c_q x c_p` | 2 | 3 -> 3 | 79.9999979362 |
| 2 | relinearize | 1 | 3 -> 3 | 79.9999979362 |
| 3 | rescale -> `c_u` | 1 | 3 -> 2 | 40.0000000000 |
| 4 | `c_d = Enc(1-d)` | 1 | 2 | 40.0000017198 |
| 5 | multiply `c_u x c_d` | 2 | 2 -> 2 | 80.0000017198 |
| 6 | relinearize | 1 | 2 -> 2 | 80.0000017198 |
| 7 | rescale -> `c_v` | 1 | 2 -> 1 | 40.0000000000 |
| 8 | `c_k = Enc(k)` | 1 | 1 | 40.0000000000 |
| 9 | `c_t = c_v - c_k` | 1 | 1 -> 1 | 40.0000000000 |
| 10 | mod-switch saldo (hanya transaksi pertama) | 1 | 3 -> 1 | 40.0000000000 |
| 11 | `c_b' = c_b - c_t` | 1 | 1 -> 1 | 40.0000000000 |

Tepat **dua perkalian ciphertext x ciphertext**, masing-masing diikuti relinearization dan rescale. Di kode, ketiganya terjadi dalam satu panggilan `Evaluator.MulFull`; tabel di atas memisahkannya agar terlihat.

Dengan acuan `p=12500, q=2, d=0.1, k=500`, tagihan terdekripsi 22000.000006 (p1) dan 22000.000031 (p2).

## Topup

`c_b' = c_b + c_amount`. Tidak ada perkalian, jadi topup tidak menambah kedalaman.

| Keadaan saldo | Yang terjadi |
|---|---|
| belum pernah bertransaksi (level L) | nominal baru juga level L; langsung dijumlahkan |
| sudah bertransaksi (level L-2) | nominal diturunkan dari L ke L-2 dengan mod-switch, lalu dijumlahkan; hasil tetap L-2 |

Setelah transaksi pertama saldo menetap di level L-2. Transaksi berikutnya mengurangkan `c_t` yang levelnya sama, sehingga tidak perlu penyelarasan dan tidak ada level yang habis. Banyaknya transaksi tidak dibatasi oleh level.

## Penyelarasan operand

`Add` dan `Sub` membutuhkan kedua operand pada level yang sama. `Evaluator.fullTransform` bekerja pada **salinan** operand yang levelnya lebih tinggi:
1. `SetScale` ke skala operand yang lain. Pada alur ini kedua skala sudah sama persis, sehingga teramati tidak mengubah level maupun skala.
2. `DropLevel` sampai levelnya sama.

## Mengapa skala konstanta tidak 2^40

Prima modulus hanya mendekati 2^40, tidak persis:

| Profil | Prima | Selisih relatif dari 2^40 |
|---|---|---|
| p1 | q1 = 1099511480321 | -1.3e-7 |
| p1 | q2 = 1099511922689 | +2.7e-7 |
| p2 | q1 = 1099511922689 | +2.7e-7 |
| p2 | q2 = 1099512938497 | +1.2e-6 |
| p2 | q3 = 1099510054913 | -1.4e-6 |

Rescale membagi dengan prima tersebut. Jika konstanta dienkripsi pada 2^40, skala hasil menjadi `2^40 * 2^40 / q_i`, sedikit meleset dari 2^40 (teramati: tagihan berskala 2^39.99999942 pada p1 dan 2^40.00000241 pada p2). Saat dikurangkan dari saldo berskala 2^40, galatnya sebanding dengan besar saldo (teramati sekitar 0.009 pada saldo 60000 di p1, di ambang toleransi 0.01).

Karena itu `p` dan `1-d` dienkripsi dengan `EncryptScalarForMul`, yaitu pada skala sama dengan prima yang akan dipakai rescale: `2^40 * q_i / q_i = 2^40`. Server juga menolak ciphertext klien yang tidak berskala default (`context_mismatch`).

## Batas
- `Transact` membutuhkan `c_q` yang masih baru (level L); selain itu ditolak `context_mismatch`.
- Perkalian ketiga pada p1 (keempat pada p2) tidak mungkin: level sudah habis (uji U07).
- Nilai yang terlalu besar pada level terendah overflow tanpa pesan galat, lihat `CKKS_NOTES.md`.
- Server tidak bisa memeriksa kecukupan saldo atau isi kuantitas, karena keduanya terenkripsi.
