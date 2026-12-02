# Ringkasan benchmark (Tabel 2.7)

Dibuat otomatis oleh `go run ./cmd/bench -report` pada 2026-12-02T04:17:05Z dari data mentah di `bench/results/raw/`.

**Prosedur.** Untuk setiap profil: 5 pengulangan pemanasan (tidak dicatat) lalu 30 pengukuran dengan masukan dan rangkaian operasi yang sama. Waktu diukur dengan jam monotonik (`time.Now`/`time.Since` di Go, `performance.now()` di Node). Median = nilai tengah (rata-rata dua nilai tengah bila n genap). **P95 nearest-rank** = elemen ke-⌈0,95·n⌉ dari data terurut dengan posisi mulai 1 (n = 30 → elemen ke-29).

Lingkungan: AMD Ryzen 7 8845HS w/ Radeon 780M Graphics, 16 core logis, RAM 7.4 GiB, Linux 6.6.87.2-microsoft-standard-WSL2 amd64, go1.26.4, github.com/tuneinsight/lattigo/v6 v6.2.0 (detail: `bench/ENVIRONMENT.md`).

## Waktu

### Pembangkitan kunci (klien, native Go)

Dipisahkan dari operasi layanan. `params` = pembentukan parameter (`NewParametersFromLiteral`, termasuk tabel NTT); `total` = jumlah keempat tahap pada run yang sama.

| Operasi | p1 median (ms) | p1 P95 (ms) | n | p2 median (ms) | p2 P95 (ms) | n |
|---|---|---|---|---|---|---|
| params | 3.715 | 4.760 | 30 | 4.482 | 6.583 | 30 |
| sk | 0.7242 | 1.509 | 30 | 1.717 | 3.671 | 30 |
| pk | 1.989 | 3.574 | 30 | 5.202 | 7.355 | 30 |
| rlk | 7.205 | 10.085 | 30 | 24.310 | 31.827 | 30 |
| total | 14.158 | 17.645 | 30 | 36.536 | 45.747 | 30 |

### Kriptografi klien (native Go, tanpa jaringan)

`encode` dan `encrypt` diukur terpisah pada run yang sama; `encode+encrypt` = keduanya. Dekripsi `balance`/`total` pada level L-2 (hasil transaksi), `metadata` pada level L.

| Operasi | p1 median (ms) | p1 P95 (ms) | n | p2 median (ms) | p2 P95 (ms) | n |
|---|---|---|---|---|---|---|
| encode amount | 0.6752 | 0.9298 | 30 | 1.693 | 3.156 | 30 |
| encrypt amount | 2.934 | 4.571 | 30 | 7.372 | 9.760 | 30 |
| encode+encrypt amount | 3.674 | 6.173 | 30 | 9.193 | 11.644 | 30 |
| encode quantity | 0.7071 | 2.237 | 30 | 1.739 | 2.273 | 30 |
| encrypt quantity | 2.978 | 3.563 | 30 | 7.272 | 8.975 | 30 |
| encode+encrypt quantity | 3.806 | 5.255 | 30 | 9.062 | 11.511 | 30 |
| encode metadata | 0.6663 | 0.9073 | 30 | 1.764 | 2.737 | 30 |
| encrypt metadata | 2.877 | 4.328 | 30 | 7.317 | 10.640 | 30 |
| encode+encrypt metadata | 3.558 | 4.994 | 30 | 9.214 | 13.377 | 30 |
| decrypt balance | 0.0373 | 0.0804 | 30 | 0.1390 | 0.2002 | 30 |
| decode balance | 0.2578 | 0.3408 | 30 | 7.428 | 10.912 | 30 |
| decrypt+decode balance | 0.3048 | 0.4080 | 30 | 7.553 | 11.113 | 30 |
| decrypt total | 0.0326 | 0.0970 | 30 | 0.1116 | 0.1883 | 30 |
| decode total | 0.1893 | 0.2719 | 30 | 7.588 | 11.220 | 30 |
| decrypt+decode total | 0.2216 | 0.3176 | 30 | 7.690 | 11.335 | 30 |
| decrypt metadata | 0.0992 | 0.2344 | 30 | 0.2733 | 0.3850 | 30 |
| decode metadata | 4.096 | 5.473 | 30 | 9.882 | 13.395 | 30 |
| decrypt+decode metadata | 4.176 | 5.656 | 30 | 10.086 | 13.693 | 30 |

### Evaluasi server (tanpa jaringan dan basis data)

Operasi yang sama dengan server (`internal/server/transact`). `mul_*` = perkalian ciphertext×ciphertext **termasuk relinearization dan rescale** (satu panggilan evaluator, tidak dapat dipisah), `sub_*` = pengurangan **termasuk penyelarasan level/skala**, `encrypt_*` = enkripsi konstanta katalog dengan pk pengguna. `topup.total` = penjumlahan saldo + nominal (termasuk penyelarasan), `transact.total` = seluruh evaluasi tagihan dan pengurangan saldo.

| Operasi | p1 median (ms) | p1 P95 (ms) | n | p2 median (ms) | p2 P95 (ms) | n |
|---|---|---|---|---|---|---|
| encrypt_price | 3.717 | 6.143 | 30 | 9.501 | 12.162 | 30 |
| mul_1 | 3.995 | 5.031 | 30 | 12.420 | 16.733 | 30 |
| encrypt_discount | 2.945 | 3.802 | 30 | 7.808 | 10.281 | 30 |
| mul_2 | 2.338 | 3.097 | 30 | 8.261 | 11.384 | 30 |
| encrypt_fixed | 2.212 | 3.239 | 30 | 6.398 | 9.241 | 30 |
| sub_fixed | 0.0347 | 0.0918 | 30 | 0.1271 | 0.4367 | 30 |
| sub_balance | 0.0373 | 0.1821 | 30 | 0.1494 | 0.3163 | 30 |
| topup.total | 0.1960 | 0.9787 | 30 | 0.5215 | 1.924 | 30 |
| transact.total | 16.271 | 20.878 | 30 | 45.516 | 58.245 | 30 |

### End-to-end (enkripsi klien → HTTP → evaluasi + SQLite → dekripsi)

Klien Go native terhadap biner server nyata (proses terpisah, SQLite) melalui HTTP lokal.

| Operasi | p1 median (ms) | p1 P95 (ms) | n | p2 median (ms) | p2 P95 (ms) | n |
|---|---|---|---|---|---|---|
| topup | 40.886 | 83.571 | 30 | 101.3 | 315.4 | 30 |
| topup.client_encrypt | 4.728 | 6.753 | 30 | 11.319 | 15.480 | 30 |
| topup.client_decrypt | 5.995 | 8.476 | 30 | 14.410 | 19.212 | 30 |
| transact | 66.921 | 148.5 | 30 | 210.9 | 311.9 | 30 |
| transact.client_encrypt | 9.434 | 13.194 | 30 | 23.931 | 30.966 | 30 |
| transact.client_decrypt | 1.457 | 2.867 | 30 | 18.270 | 25.899 | 30 |

### Pembangkitan kunci (WebAssembly, Node)

Fungsi jembatan `genKeys` menggabungkan params+sk+pk+rlk dan serialisasi Base64 dalam satu panggilan; diukur gabungan.

| Operasi | p1 median (ms) | p1 P95 (ms) | n | p2 median (ms) | p2 P95 (ms) | n |
|---|---|---|---|---|---|---|
| genKeys | 24.425 | 34.156 | 30 | 109.8 | 135.2 | 30 |

### Kriptografi klien (WebAssembly, Node)

Fungsi jembatan menggabungkan decode Base64 kunci (di-cache), encode, enkripsi, dan serialisasi Base64 dalam satu panggilan.

| Operasi | p1 median (ms) | p1 P95 (ms) | n | p2 median (ms) | p2 P95 (ms) | n |
|---|---|---|---|---|---|---|
| encryptScalar amount | 14.649 | 20.416 | 30 | 37.384 | 71.134 | 30 |
| encryptScalar quantity | 14.543 | 23.499 | 30 | 36.326 | 61.430 | 30 |
| encryptVector metadata | 14.283 | 19.690 | 30 | 39.039 | 53.829 | 30 |
| decryptScalar balance | 2.034 | 4.846 | 30 | 44.028 | 58.123 | 30 |
| decryptScalar total | 1.703 | 2.373 | 30 | 43.861 | 61.254 | 30 |
| decryptVector metadata | 22.480 | 33.853 | 30 | 58.413 | 78.689 | 30 |

### WASM vs native (median)

| Operasi | p1 native (ms) | p1 WASM (ms) | rasio | p2 native (ms) | p2 WASM (ms) | rasio |
|---|---|---|---|---|---|---|
| pembangkitan kunci (params+sk+pk+rlk) | 14.158 | 24.425 | 1.73x | 36.536 | 109.8 | 3.01x |
| encode+enkripsi nominal | 3.674 | 14.649 | 3.99x | 9.193 | 37.384 | 4.07x |
| encode+enkripsi metadata (3 slot) | 3.558 | 14.283 | 4.01x | 9.214 | 39.039 | 4.24x |
| dekripsi+decode saldo | 0.3048 | 2.034 | 6.67x | 7.553 | 44.028 | 5.83x |
| dekripsi+decode metadata | 4.176 | 22.480 | 5.38x | 10.086 | 58.413 | 5.79x |

## Ukuran artefak (data hasil serialisasi)

Ukuran biner = keluaran `MarshalBinary`/`MarshalJSON` Lattigo; Base64 = panjang string di JSON. 1 KiB = 1024 byte.

| Artefak | p1 biner (byte) | p1 biner (KiB) | p1 Base64 (byte) | p1 Base64 (KiB) | p2 biner (byte) | p2 biner (KiB) | p2 Base64 (byte) | p2 Base64 (KiB) |
|---|---|---|---|---|---|---|---|---|
| crypto.wasm (raw / gzip) | 13662769 | 13342.5 | 3202731 | 3127.7 | 13662769 | 13342.5 | 3202731 | 3127.7 |
| profile (name) | 2 | 0.0 | 4 | 0.0 | 2 | 0.0 | 4 | 0.0 |
| secret_key | 262192 | 256.0 | 349592 | 341.4 | 655416 | 640.1 | 873888 | 853.4 |
| public_key | 524392 | 512.1 | 699192 | 682.8 | 1310840 | 1280.1 | 1747788 | 1706.8 |
| relin_key | 1573216 | 1536.3 | 2097624 | 2048.5 | 5243408 | 5120.5 | 6991212 | 6827.4 |
| ct_balance_fresh | 393664 | 384.4 | 524888 | 512.6 | 1049040 | 1024.5 | 1398720 | 1365.9 |
| ct_topup_amount | 393664 | 384.4 | 524888 | 512.6 | 1049040 | 1024.5 | 1398720 | 1365.9 |
| ct_quantity | 393664 | 384.4 | 524888 | 512.6 | 1049040 | 1024.5 | 1398720 | 1365.9 |
| ct_metadata | 393664 | 384.4 | 524888 | 512.6 | 1049040 | 1024.5 | 1398720 | 1365.9 |
| ct_total | 131488 | 128.4 | 175320 | 171.2 | 524720 | 512.4 | 699628 | 683.2 |
| ct_balance_after_transact | 131488 | 128.4 | 175320 | 171.2 | 524720 | 512.4 | 699628 | 683.2 |
| json_activate_request | 3321791 | 3243.9 | 3321791 | 3243.9 | 10137807 | 9900.2 | 10137807 | 9900.2 |
| json_topup_request | 524905 | 512.6 | 524905 | 512.6 | 1398737 | 1366.0 | 1398737 | 1366.0 |
| json_transact_request | 1049857 | 1025.3 | 1049857 | 1025.3 | 2797521 | 2732.0 | 2797521 | 2732.0 |
| json_transact_response | 350719 | 342.5 | 350719 | 342.5 | 1399335 | 1366.5 | 1399335 | 1366.5 |

## Perbandingan otomatis p2 terhadap p1 (rasio median)

| Besaran | Rasio |
|---|---|
| pembangkitan kunci total | 2.58x |
| relinearization key | 3.37x |
| encode+enkripsi | 2.50x |
| dekripsi saldo | 24.78x |
| Mult + relin + rescale (1) | 3.11x |
| Mult + relin + rescale (2) | 3.53x |
| evaluasi Transact | 2.80x |
| end-to-end Transact | 3.15x |
| ukuran public key | 2.50x |
| ukuran relinearization key | 3.33x |
| ukuran ciphertext saldo (level L) | 2.66x |

Lingkungan WASM: `{"node":"v24.14.0","platform":"win32/x64","v8":"13.6.233.17-node.41"}`
