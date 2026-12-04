# Kontrak REST API Server (v1)

Status: **usulan untuk dibekukan di issue #1 (S0.4)**. Perubahan setelah dibekukan hanya lewat diskusi di issue tersebut.

The "client" is the user's browser: all encryption/decryption runs there (Lattigo compiled to WebAssembly, see `CRYPTO_BRIDGE.md`) and the browser calls this API directly. Server hanya menerima/menyimpan artefak publik dan ciphertext. Semua nilai sensitif (saldo, nominal topup, kuantitas, total tagihan, metadata) berupa **ciphertext biner pustaka yang di-encode Base64 standar (RFC 4648, dengan padding)** di dalam JSON. Tidak ada endpoint yang mengembalikan plaintext hasil dekripsi.

## Ketentuan umum
- Base URL dev: `http://localhost:8000`. **CORS**: the server answers preflight (`OPTIONS`) and allows only the origin in `ALLOWED_ORIGIN` (the web GUI), with methods `GET, POST, OPTIONS` and header `Content-Type`. Content-Type request/respons: `application/json; charset=utf-8`.
- `user_id`: string `^[a-z0-9_-]{3,32}$`.
- Field tak dikenal ditolak (`400 invalid_json`). Body maksimum `MAX_BODY_BYTES` (default **48 MiB**; Activate on profile p2 is about 36.3 MiB after Base64 because pk 1.25 MiB + relin key 5 MiB + 4 galois keys of 5 MiB each are sent, and about 11.2 MiB on p1).
- Base64 string kosong atau tidak valid -> `400 invalid_payload`.
- Penolakan **tidak** mengubah saldo maupun riwayat. Pembaruan saldo + penambahan riwayat disimpan atomik.
- Waktu memakai RFC 3339 UTC.
- Format kawat: `public_key`, `relin_key`, dan setiap elemen `galois_keys` berupa serialisasi mentah pustaka (Base64); setiap `enc_*` berupa amplop `ckks.Ciphertext` (nama profil + serialisasi pustaka). Ciphertext profil lain atau berskala bukan default -> `400 context_mismatch`; blob berbentuk secret key di field mana pun -> `400 secret_key_rejected`.

## Endpoint

### 1. Activate - `POST /accounts`
Request:
```json
{
  "user_id": "vanessa",
  "profile": "p1",
  "public_key": "<b64>",
  "relin_key": "<b64>",
  "galois_keys": ["<b64 rotasi 1>", "<b64 rotasi 2>", ...],
  "enc_balance": "<b64 ciphertext Enc(0)>"
}
```
Respons `201 Created`:
```json
{"status": "activated", "user_id": "vanessa", "enc_balance": "<b64>"}
```
Catatan: payload **tidak boleh** memuat secret key. Server menolak bila salah satu blob bukan tipe yang diharapkan (`400 secret_key_rejected` bila terdeteksi sebagai sk). `profile` adalah nama profil CKKS (mis. `p1`, `p2`, lihat `config/profiles.yaml`) dan harus salah satu dari `ALLOWED_PROFILES` (`400 context_mismatch`); `public_key`, `relin_key`, `galois_keys`, dan `enc_balance` harus dibuat dengan profil tersebut (`400 context_mismatch` bila tidak cocok). `user_id` sudah ada -> `409 account_exists`.

`galois_keys` adalah kunci rotasi (Galois) yang dipakai server untuk menjumlahkan slot ciphertext (transaksi multi-item). Isinya tepat `galois_key_count` kunci dari profil (lihat `config/profiles.yaml`; saat ini 4 untuk `p1` dan `p2`), berurutan: elemen ke-i memutar slot ke kiri sejauh 2^i (1, 2, 4, 8). Jumlah atau urutan yang salah, atau blob yang bukan kunci rotasi profil tersebut -> `400 invalid_payload` (sama seperti `public_key`/`relin_key` yang tidak valid); blob berbentuk secret key -> `400 secret_key_rejected`. Kunci dibuat di level penuh profil.

### 2. CheckBalance - `GET /accounts/{user_id}/balance`
Respons `200 OK`:
```json
{"user_id": "vanessa", "enc_balance": "<b64>"}
```
Akun belum aktif -> `404 account_not_found`.

### 3. Topup - `POST /accounts/{user_id}/topup`
Request: `{"enc_amount": "<b64>"}`
Respons `200 OK`: `{"user_id": "vanessa", "enc_balance": "<b64 saldo baru>"}`.
Server menghitung `c_b' = c_b (+) c_amount` setelah menyelaraskan level dan skala. Akun belum aktif -> `404`.

### 4. Transact - `POST /accounts/{user_id}/transactions`
Request:
```json
{
  "product_id": "P001",
  "discount_code": "COMBO",
  "enc_quantity": "<b64 Enc(q)>",
  "enc_metadata": "<b64 Enc(transaction log)>"
}
```
`discount_code` boleh `null`/dihilangkan (dianggap `NONE`). Respons `201 Created`:
```json
{"transaction_id": "01JABC...", "enc_total": "<b64>", "enc_balance": "<b64>"}
```
Server menghitung `t = (p * q * (1 - d)) - k` dengan dua perkalian ciphertext x ciphertext (masing-masing diikuti relinearization dan rescaling), lalu `c_b' = c_b (-) c_t`. **Tidak ada pemeriksaan kecukupan saldo**; saldo boleh negatif dan klien yang menampilkannya. `product_id` atau `discount_code` tak dikenal -> `404 product_not_found` / `404 discount_not_found`. Evaluasi gagal (level habis, kunci tidak cocok) -> `400 evaluation_failed`.

### 4b. TransactBatch - `POST /accounts/{user_id}/transactions/batch`
Satu pembelian berisi beberapa item (keranjang), dihitung sekaligus dengan SIMD: kuantitas semua item dikemas dalam **satu** ciphertext, satu slot per item. Endpoint 4 tetap ada untuk pembelian satu produk.

Request:
```json
{
  "items": [
    {"product_id": "P001", "discount_code": "COMBO"},
    {"product_id": "P004"}
  ],
  "enc_quantities": "<b64 Enc([q_1, q_2, ..., q_n])>",
  "enc_metadata": "<b64 Enc(transaction log berisi n item)>"
}
```
- `items` berisi 1 sampai `2^galois_key_count` item (saat ini **16** untuk `p1` dan `p2`). Urutan `items` = urutan slot: item ke-i memakai slot i dari `enc_quantities`. `product_id` dan `discount_code` tetap terbuka seperti di endpoint 4; `discount_code` per item boleh `null`/dihilangkan (`NONE`).
- `product_id` yang sama tidak boleh muncul dua kali (klien menjumlahkan kuantitasnya sendiri).
- `enc_quantities` harus ciphertext segar (level teratas) dari profil akun. Slot di luar `0..n-1` tidak dipakai: harga di slot tersebut 0, jadi isinya tidak memengaruhi total.
- `enc_metadata` adalah log transaksi `pkg/contract` berisi semua item; server tidak membacanya dan menyimpannya untuk riwayat.

Respons `201 Created` (sama dengan endpoint 4, satu entri riwayat untuk seluruh keranjang):
```json
{"transaction_id": "01JABC...", "enc_total": "<b64>", "enc_balance": "<b64>"}
```
Server mengenkripsi vektor katalog `p`, `(1 - d)`, dan `k` (satu slot per item) dengan public key pengguna, lalu menghitung
`t_i = p_i * q_i * (1 - d_i) - k_i` untuk semua slot sekaligus (dua perkalian ciphertext x ciphertext, sama seperti endpoint 4), menjumlahkan slot `0..N-1` ke slot 0 dengan rotasi Galois (`N` = pangkat dua terkecil >= n, `log2 N` rotasi), lalu `c_b' = c_b (-) c_t`. Slot 0 `enc_total` = total keranjang. **Slot lain tidak dibersihkan** (berisi jumlah parsial) dan ikut dikurangkan dari saldo: klien hanya membaca slot 0. Akibatnya slot 1+ saldo terus bertambah seiring total belanja dan pada `p1` akhirnya dapat overflow tanpa error (lihat `SIMD_PLAN.md`, batasan yang diterima).

Galat: `items` kosong, lebih dari batas, atau berisi `product_id` ganda -> `400 invalid_cart`. Field hilang/tipe salah -> `400 invalid_json`. `enc_quantities` bukan ciphertext segar profil akun -> `400 context_mismatch`. `product_id`/`discount_code` tak dikenal -> `404 product_not_found` / `404 discount_not_found`. Evaluasi gagal -> `400 evaluation_failed`. **Tidak ada pemeriksaan kecukupan saldo**, sama seperti endpoint 4.

### 5. GetTransact - `GET /accounts/{user_id}/transactions`
Respons `200 OK`:
```json
{
  "user_id": "vanessa",
  "transactions": [
    {"transaction_id": "01JABC...", "enc_metadata": "<b64>", "enc_total": "<b64>", "created_at": "2026-11-25T10:00:00Z"}
  ]
}
```
Daftar kosong dikembalikan sebagai `[]`. Urutan: terlama ke terbaru. Pembelian dari endpoint 4 dan 4b tampil dengan bentuk yang sama; jumlah item hanya terlihat setelah klien mendekripsi `enc_metadata`.

### Pendukung - `GET /catalog`
Data non-sensitif untuk klien (ID produk, nama, harga dasar, aturan diskon):
```json
{
  "products": [{"product_id": "P001", "numeric_id": 1, "name": "Nezuko Kamado", "base_price": 12500, "image_url": "https://…", "zoom": 1, "pan_x": 0.5, "pan_y": 0}],
  "discounts": [{"code": "COMBO", "numeric_id": 3, "percent": 0.1, "fixed": 500}]
}
```
`GET /healthz` -> `200 {"status":"ok","service":"server"}`.

## Kode status dan galat
| Status | `error` | Kondisi |
|---|---|---|
| 200 / 201 | - | berhasil |
| 400 | `invalid_json` | JSON/tipe/field salah |
| 400 | `invalid_cart` | `items` kosong, melebihi batas keranjang, atau berisi produk ganda (endpoint 4b) |
| 400 | `invalid_payload` | Base64 tidak valid, biner tidak dapat dimuat |
| 400 | `context_mismatch` | parameter/kunci tidak cocok dengan profil atau akun |
| 400 | `secret_key_rejected` | payload memuat secret key |
| 400 | `evaluation_failed` | pustaka menolak operasi |
| 404 | `account_not_found` | akun belum aktif (dipilih 404, bukan 400) |
| 404 | `product_not_found`, `discount_not_found` | ID tidak ada di katalog |
| 409 | `account_exists` | aktivasi ganda |
Bentuk galat: `{"error": "<kode>", "detail": "<teks tanpa ciphertext>"}`.

## Skema pemetaan ID (S0.6)
- `product_id` string (mis. `P001`) dan `discount_code` string tetap **terbuka** (server membutuhkannya untuk mencari harga dan aturan diskon). Ini dibahas di laporan sebagai metadata yang masih terlihat.
- `enc_metadata` adalah log transaksi terenkripsi dari `pkg/contract` (`EncryptTransactionLog`), satu ciphertext per pesanan yang memuat **semua item** pesanan. Tata letak slot:
  `[magic 515711, panjang total, id, jumlah_item, item_1, ..., item_n]` dengan `item = [produk, kuantitas, diskon]`; setiap string disimpan sebagai panjangnya (dalam slot) diikuti potongan 6 byte per slot. Server tidak membaca isinya, hanya menyimpannya untuk riwayat. Endpoint saat ini menerima satu produk per pesanan, jadi klien mengirim log berisi satu item.
- Pemulihan: setiap slot dibulatkan `round(nilai)`; bila `|nilai - round(nilai)| > 0.25` klien menampilkan peringatan "metadata tidak pasti", dan di atas 0.4 log ditolak. Log berformat lama (magic 515710, satu item) ditolak.

## Toleransi dan batas nilai (S0.6)
- Galat uji uang: `e_abs <= 1e-2` sebagai awal; ketatkan menjadi `1e-3` setelah A1 mengukur galat nyata. Dasar acuan memakai `math/big`. `e_rel` tidak terdefinisi bila acuan = 0.
- Batas nilai: pada level terendah, `|nilai| * scale < q0/2`. Dengan scale 2^40 dan q0 60 bit, |nilai| maksimum sekitar 5,2 x 10^5. Nilai lebih besar bisa overflow **tanpa error** (hasil salah). Klien menolak topup/transaksi di atas batas (default 500000).

## Pertanyaan terbuka untuk QnA
1. Tabel 2.4 menulis masukan `Transact` = "ID pengguna dan ciphertext nominal pengisian saldo", sedangkan Algoritma 1 membutuhkan `c_q`, `c_m`, harga, diskon. Kontrak ini mengikuti Algoritma 1.
2. Apakah serialisasi biner bawaan pustaka untuk `public_key`, `relin_key`, `galois_keys` terpisah (parameter cukup diidentifikasi lewat nama `profile`) sudah memenuhi Tabel 2.3?
3. Apakah `409` untuk aktivasi ganda dapat diterima?
