# Alur Evaluasi Homomorfik (B3.4)

Dokumen ini menjelaskan apa yang terjadi pada **level** dan **skala** ciphertext di setiap langkah evaluasi server. Kode: `internal/server/transact/transact.go` (satu produk), `internal/server/transact/batch.go` (keranjang) dan `pkg/ckks/evaluator.go` (operasi). Semua angka diamati dengan Lattigo v6.2.0 pada profil `p1` dan `p2`.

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

## TransactBatch (keranjang), langkah per langkah

`POST /accounts/{user_id}/transactions/batch` menagih satu keranjang berisi `n` produk (1..16) dalam satu kali evaluasi. Klien mengirim **satu** ciphertext `c_q` yang slot ke-`i`-nya berisi kuantitas produk ke-`i`; server mengenkripsi harga, faktor diskon, dan potongan tetap sebagai vektor dengan urutan slot yang sama, lalu menghitung semua baris sekaligus (SIMD):

```
slot i:  t_i = (p_i * q_i * (1 - d_i)) - k_i              // semua slot dalam dua perkalian
c_t   = InnerSum(c_v - c_k, N)                            // slot 0 = t_0 + ... + t_(N-1)
c_b'  = c_b - c_t
```

`N` adalah pangkat dua terkecil yang `>= n`. Vektor konstanta berisi 0 setelah produk terakhir, sehingga isi slot `c_q` yang tidak terpakai tidak ikut ke total. `InnerSum` melakukan `log2(N)` kali "rotasi lalu jumlahkan" (rotasi 1, 2, 4, 8) dengan Galois key milik pengguna (`galois_key_count = 4`, jadi `N <= 16`).

```mermaid
flowchart TD
    q["c_q = Enc([q_0, ..., q_(n-1)]) dari klien<br/>level L, 2^40"]
    m["perkalian dan pengurangan per slot<br/>persis seperti Transact<br/>level L-2, 2^40"]
    s1["rotasi 1, lalu tambah"]
    s2["rotasi 2, lalu tambah"]
    s3["... sampai rotasi N/2"]
    t["c_t: slot 0 = total keranjang<br/>level L-2, 2^40"]
    nb["c_b' = c_b - c_t<br/>level L-2, 2^40"]
    q --> m --> s1 --> s2 --> s3 --> t --> nb
```

Diamati dengan keranjang tiga produk (`N = 4`): `3 x 12500` dengan COMBO, `2 x 9000` tanpa diskon, `1 x 15000` dengan DISC10.

| # | Langkah | Level p1 | log2(skala) p1 | Level p2 | log2(skala) p2 |
|---|---|---|---|---|---|
| 0 | `c_q` baru dari klien | 2 | 40.0000000000 | 3 | 40.0000000000 |
| 0 | `c_p = EncVec(p_i)` | 2 | 40.0000003870 | 3 | 39.9999979362 |
| 1 | `c_u = c_q x c_p` (multiply, relinearize, rescale) | 1 | 40.0000000000 | 2 | 40.0000000000 |
| 2 | `c_d = EncVec(1 - d_i)` | 1 | 39.9999998065 | 2 | 40.0000017198 |
| 3 | `c_v = c_u x c_d` | 0 | 40.0000000000 | 1 | 40.0000000000 |
| 4 | `c_v - c_k` (slot i = `t_i`) | 0 | 40.0000000000 | 1 | 40.0000000000 |
| 5 | `InnerSum(·, 4)`: rotasi 1 + tambah, rotasi 2 + tambah | 0 | 40.0000000000 | 1 | 40.0000000000 |
| 6 | `c_b' = c_b - c_t` | 0 | 40.0000000000 | 1 | 40.0000000000 |

- Level dan skala sama dengan `Transact`: tetap **dua perkalian**, dan konstanta yang dikalikan memakai `EncryptVectorForMul` (versi vektor dari `EncryptScalarForMul`, lihat di bawah). Rotasi (key switching) dan penjumlahan **tidak mengubah level maupun skala**, jadi saldo tetap menetap di L-2 dan keranjang dapat dicampur bebas dengan pembelian satu produk dan topup.
- Hasil keranjang contoh: total terdekripsi 64750.0000 (p1) dan 64749.9999 (p2), sama dengan `33250 + 18000 + 13500`.
- Rotasi bersifat siklis atas seluruh slot, sehingga slot lain dari `c_t` berisi jumlah parsial, misalnya slot 1 = `t_1 + t_2 + t_3 + t_4` = 31500 dan slot 2 = 13500 pada contoh di atas. Server tidak menyaring slot itu, jadi saldo pada slot 1 dan 2 menjadi -31500 dan -13500. Hanya slot 0 yang bermakna; lihat bagian Batas.
- `Transact` tetap memakai rumus skalar (tanpa rotasi) dan hanya menyentuh slot 0 saldo. GUI memilih endpoint per checkout: satu produk lewat `transactions`, dua atau lebih lewat `transactions/batch`.

Waktu evaluasi server (native, median dari 5, satu mesin):

| | p1 | p2 |
|---|---|---|
| `Transact` (1 produk) | 18 ms | 58 ms |
| `TransactBatch`, 2 produk | 18 ms | 57 ms |
| `TransactBatch`, 4 produk | 18 ms | 68 ms |
| `TransactBatch`, 16 produk | 23 ms | 77 ms |

Keranjang 16 produk hanya sedikit lebih lama dari satu pembelian biasa, karena biaya utamanya ada pada dua perkalian, bukan pada empat rotasi. Membeli 16 produk satu per satu akan butuh 16 evaluasi (dan 16 ciphertext kuantitas).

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
- `TransactBatch` menerima 1..`2^galois_key_count` = 16 produk, masing-masing paling banyak sekali (`400 invalid_cart`); `c_q` juga harus masih baru.
- **Tanpa masking slot.** Setiap pembelian keranjang mengurangkan jumlah parsial dari slot 1 dan seterusnya pada saldo, dan slot itu tidak pernah dikembalikan (topup dan pembelian satu produk hanya menyentuh slot 0). Besarnya tumbuh dengan total belanja keranjang selama umur akun. Pada p1 saldo berada di level 0 dengan batas aman sekitar 2^19 (~524 ribu) per slot; begitu ada slot yang overflow, slot 0 ikut salah tanpa pesan galat, dan penjaga overflow di klien hanya memeriksa slot 0. Keterbatasan ini diterima untuk proyek ini.
