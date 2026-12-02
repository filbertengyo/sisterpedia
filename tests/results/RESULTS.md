# Hasil pengujian U01-U12 dan rangkaian transaksi

Dibuat otomatis oleh `go test -tags e2e ./tests/e2e/` pada 2026-12-02T03:35:35Z.

- Profil: p1, p2; pustaka github.com/tuneinsight/lattigo/v6 v6.2.0; Go go1.26.4, linux/amd64
- Server: biner `cmd/server` sebagai proses terpisah, SQLite sementara; klien: `pkg/ckks` (kode yang sama dengan WASM di browser) di proses uji.
- **Toleransi galat uang (ditetapkan sebelum uji): e_abs <= 0.01**; metadata: |nilai - bulat| <= 0.25. Galat relatif e_rel = e_abs/|y| dan ditulis `n/a` bila y = 0.
- Acuan dihitung dengan `math/big` (rasional eksak); nilai aktual adalah hasil dekripsi **sebelum** pembulatan.
- Ringkasan: **24/24 skenario lulus**.

## Ringkasan

| ID | Profil | Kategori | Diharapkan | Aktual | Lulus |
|---|---|---|---|---|---|
| U01 | p1 | Aktivasi dan saldo awal | 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a) | saldo mentah 2.953425534e-10 (e_abs 2.953e-10, e_rel n/a) | ya |
| U01 | p2 | Aktivasi dan saldo awal | 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a) | saldo mentah 2.715858808e-10 (e_abs 2.716e-10, e_rel n/a) | ya |
| U02 | p1 | Persistensi kunci dan sesi | Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru | saldo 52999.999983, riwayat 1 entri (true), kunci sama: true | ya |
| U02 | p2 | Persistensi kunci dan sesi | Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru | saldo 53000.000009, riwayat 1 entri (true), kunci sama: true | ya |
| U03 | p1 | Isolasi antarpengguna | Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67 | A=12345.670000, B=-4499.999995; sk B pada ciphertext A -> -3.54645e+31 (salah, tanpa pesan galat) | ya |
| U03 | p2 | Isolasi antarpengguna | Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67 | A=12345.670000, B=-4500.000015; sk B pada ciphertext A -> -1.60937e+43 (salah, tanpa pesan galat) | ya |
| U04 | p1 | Topup berulang | Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01) | saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 1.701e-09 | ya |
| U04 | p2 | Topup berulang | Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01) | saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 6.416e-09 | ya |
| U05 | p1 | Transaksi dan riwayat | Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar | 4 transaksi tercatat, metadata cocok: true, max e_abs 2.740e-05 | ya |
| U05 | p2 | Transaksi dan riwayat | Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar | 4 transaksi tercatat, metadata cocok: true, max e_abs 7.742e-05 | ya |
| U06 | p1 | Saldo tidak mencukupi | Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi | transaksi diterima, saldo -7500.000033, negatif terdeteksi: true | ya |
| U06 | p2 | Saldo tidak mencukupi | Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi | transaksi diterima, saldo -7500.000047, negatif terdeteksi: true | ya |
| U07 | p1 | Batas kedalaman perkalian | Perkalian ke-1..2 berhasil dalam toleransi; perkalian ke-3 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi | 2 perkalian berhasil dalam toleransi; perkalian ke-3: ditolak pustaka=true, hasil di luar toleransi=false | ya |
| U07 | p2 | Batas kedalaman perkalian | Perkalian ke-1..3 berhasil dalam toleransi; perkalian ke-4 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi | 3 perkalian berhasil dalam toleransi; perkalian ke-4: ditolak pustaka=true, hasil di luar toleransi=false | ya |
| U08 | p1 | Muatan dan ciphertext tidak valid | Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah | a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 2.431e+31) | ya |
| U08 | p2 | Muatan dan ciphertext tidak valid | Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah | a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 4.184e+42) | ya |
| U09 | p1 | Kunci evaluasi berbeda | Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya) | terisolasi: -1.91736e+07 (e_abs 1.920e+07); via server: aktivasi diterima=true, total 5.50511e+06 (e_abs 5.483e+06) | ya |
| U09 | p2 | Kunci evaluasi berbeda | Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya) | terisolasi: 1.48132e+18 (e_abs 1.481e+18); via server: aktivasi diterima=true, total -1.7254e+19 (e_abs 1.725e+19) | ya |
| U10 | p1 | Akun belum aktif | CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404) | 4/4 panggilan mengembalikan 404 account_not_found | ya |
| U10 | p2 | Akun belum aktif | CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404) | 4/4 panggilan mengembalikan 404 account_not_found | ya |
| U11 | p1 | Batas nilai (overflow) | Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat | penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 4.76811e+08 | ya |
| U11 | p2 | Batas nilai (overflow) | Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat | penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 1.23364e+08 | ya |
| U12 | p1 | Permintaan serentak | Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang) | gagal 0, saldo 14999.999981, riwayat 3 entri | ya |
| U12 | p2 | Permintaan serentak | Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang) | gagal 0, saldo 15000.000006, riwayat 3 entri | ya |

## Rangkaian transaksi (>= 5 per profil)

Setiap perubahan saldo dibandingkan dengan acuan (`chains.csv`); total tagihan di `chains_totals.csv`.

| Profil | Rangkaian | Operasi | Topup | Tanpa diskon | Dengan diskon | max e_abs | max e_rel | Lulus |
|---|---|---|---|---|---|---|---|---|
| p1 | C1-campuran | 6 | 2 | 1 | 3 | 4.903e-05 | 9.992e-10 | ya |
| p1 | C2-desimal | 6 | 3 | 1 | 2 | 4.761e-05 | 6.709e-09 | ya |
| p1 | C3-nilai-besar | 5 | 2 | 1 | 2 | 1.923e-04 | 2.747e-08 | ya |
| p1 | C4-panjang | 20 | 10 | 0 | 10 | 9.177e-06 | 7.091e-10 | ya |
| p1 | C5-saldo-negatif | 5 | 2 | 1 | 2 | 1.257e-05 | 1.257e-08 | ya |
| p2 | C1-campuran | 6 | 2 | 1 | 3 | 1.324e-04 | 6.101e-09 | ya |
| p2 | C2-desimal | 6 | 3 | 1 | 2 | 1.811e-04 | 2.035e-08 | ya |
| p2 | C3-nilai-besar | 5 | 2 | 1 | 2 | 1.556e-03 | 2.036e-07 | ya |
| p2 | C4-panjang | 20 | 10 | 0 | 10 | 1.096e-05 | 1.519e-09 | ya |
| p2 | C5-saldo-negatif | 5 | 2 | 1 | 2 | 1.106e-05 | 1.475e-09 | ya |

## Detail skenario

### U01 (p1) — Aktivasi dan saldo awal

- **Masukan:** user_id=u01-p1-289580, saldo awal Enc(0)
- **Diharapkan:** 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a)
- **Aktual:** saldo mentah 2.953425534e-10 (e_abs 2.953e-10, e_rel n/a)
- **Lulus:** true
- **Langkah:**
  1. Klien membangkitkan sk, pk, rlk (p1) dan mengenkripsi 0; POST /accounts tanpa secret key -> 201
  2. GET /accounts/u01-p1-289580/balance -> ciphertext; dekripsi di klien

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo dari respons Activate | 0.00 | 0.00000000 | 2.953e-10 | n/a | true |
| saldo dari CheckBalance | 0.00 | 0.00000000 | 2.953e-10 | n/a | true |

### U01 (p2) — Aktivasi dan saldo awal

- **Masukan:** user_id=u01-p2-289580, saldo awal Enc(0)
- **Diharapkan:** 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a)
- **Aktual:** saldo mentah 2.715858808e-10 (e_abs 2.716e-10, e_rel n/a)
- **Lulus:** true
- **Langkah:**
  1. Klien membangkitkan sk, pk, rlk (p2) dan mengenkripsi 0; POST /accounts tanpa secret key -> 201
  2. GET /accounts/u01-p2-289580/balance -> ciphertext; dekripsi di klien

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo dari respons Activate | 0.00 | 0.00000000 | 2.716e-10 | n/a | true |
| saldo dari CheckBalance | 0.00 | 0.00000000 | 2.716e-10 | n/a | true |

### U02 (p1) — Persistensi kunci dan sesi

- **Masukan:** user_id=u02-p1-289580; topup 75000; beli P001 x2 COMBO; ekspor kunci ke params.json/secret.key/public.key/relin.key
- **Diharapkan:** Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru
- **Aktual:** saldo 52999.999983, riwayat 1 entri (true), kunci sama: true
- **Lulus:** true
- **Langkah:**
  1. Aktivasi, topup 75000, transaksi P001 x2 COMBO; ekspor kunci ke berkas: keyset.json
  2. Server dihentikan (PID 8195) dan dijalankan ulang (PID 8211) dengan basis data SQLite yang sama
  3. Klien dijalankan ulang: kunci dimuat dari berkas (validasi pasangan kunci), tanpa keygen; public key identik: true
  4. CheckBalance dan GetTransact setelah restart; riwayat: 1 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah restart | 53000.00 | 52999.99998291 | 1.709e-05 | 3.225e-10 | true |
| total riwayat setelah restart | 22000.00 | 22000.00001709 | 1.709e-05 | 7.767e-10 | true |

### U02 (p2) — Persistensi kunci dan sesi

- **Masukan:** user_id=u02-p2-289580; topup 75000; beli P001 x2 COMBO; ekspor kunci ke params.json/secret.key/public.key/relin.key
- **Diharapkan:** Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru
- **Aktual:** saldo 53000.000009, riwayat 1 entri (true), kunci sama: true
- **Lulus:** true
- **Langkah:**
  1. Aktivasi, topup 75000, transaksi P001 x2 COMBO; ekspor kunci ke berkas: keyset.json
  2. Server dihentikan (PID 8211) dan dijalankan ulang (PID 8224) dengan basis data SQLite yang sama
  3. Klien dijalankan ulang: kunci dimuat dari berkas (validasi pasangan kunci), tanpa keygen; public key identik: true
  4. CheckBalance dan GetTransact setelah restart; riwayat: 1 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah restart | 53000.00 | 53000.00000873 | 8.727e-06 | 1.647e-10 | true |
| total riwayat setelah restart | 22000.00 | 21999.99999127 | 8.732e-06 | 3.969e-10 | true |

### U03 (p1) — Isolasi antarpengguna

- **Masukan:** akun A=u03a-p1-289580 topup 12345.67; akun B=u03b-p1-289580 topup 500 lalu beli P005 x1
- **Diharapkan:** Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67
- **Aktual:** A=12345.670000, B=-4499.999995; sk B pada ciphertext A -> -3.54645e+31 (salah, tanpa pesan galat)
- **Lulus:** true
- **Langkah:**
  1. Dua akun dengan pasangan kunci berbeda; transaksi masing-masing
  2. Ciphertext saldo A didekripsi dengan sk B: hasil -3.54645e+31

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo A dengan sk A | 12345.67 | 12345.67000000 | 2.823e-09 | 2.287e-13 | true |
| saldo B dengan sk B | -4500.00 | -4499.99999542 | 4.579e-06 | 1.017e-09 | true |

> Dekripsi dengan kunci yang salah tidak menimbulkan galat dari pustaka; hasilnya angka acak (e_abs 3.546e+31 terhadap 12345.67).

### U03 (p2) — Isolasi antarpengguna

- **Masukan:** akun A=u03a-p2-289580 topup 12345.67; akun B=u03b-p2-289580 topup 500 lalu beli P005 x1
- **Diharapkan:** Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67
- **Aktual:** A=12345.670000, B=-4500.000015; sk B pada ciphertext A -> -1.60937e+43 (salah, tanpa pesan galat)
- **Lulus:** true
- **Langkah:**
  1. Dua akun dengan pasangan kunci berbeda; transaksi masing-masing
  2. Ciphertext saldo A didekripsi dengan sk B: hasil -1.60937e+43

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo A dengan sk A | 12345.67 | 12345.66999999 | 1.080e-08 | 8.747e-13 | true |
| saldo B dengan sk B | -4500.00 | -4500.00001541 | 1.541e-05 | 3.424e-09 | true |

> Dekripsi dengan kunci yang salah tidak menimbulkan galat dari pustaka; hasilnya angka acak (e_abs 1.609e+43 terhadap 12345.67).

### U04 (p1) — Topup berulang

- **Masukan:** topup berturut-turut: 100000, 2500.75, 0.5, 33333.33, 1, 12345.67
- **Diharapkan:** Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01)
- **Aktual:** saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 1.701e-09
- **Lulus:** true
- **Langkah:**
  1. 6 kali POST /accounts/u04-p1-289580/topup dengan Enc(nominal); dekripsi saldo setelah setiap langkah

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah topup #1 (+100000) | 100000.00 | 100000.00000000 | 5.821e-11 | 5.821e-16 | true |
| saldo setelah topup #2 (+2500.75) | 102500.75 | 102500.75000000 | 6.257e-10 | 6.105e-15 | true |
| saldo setelah topup #3 (+0.5) | 102501.25 | 102501.25000000 | 1.135e-09 | 1.107e-14 | true |
| saldo setelah topup #4 (+33333.33) | 135834.58 | 135834.58000000 | 1.701e-09 | 1.252e-14 | true |
| saldo setelah topup #5 (+1) | 135835.58 | 135835.58000000 | 1.643e-09 | 1.209e-14 | true |
| saldo setelah topup #6 (+12345.67) | 148181.25 | 148181.25000000 | 1.630e-09 | 1.100e-14 | true |

### U04 (p2) — Topup berulang

- **Masukan:** topup berturut-turut: 100000, 2500.75, 0.5, 33333.33, 1, 12345.67
- **Diharapkan:** Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01)
- **Aktual:** saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 6.416e-09
- **Lulus:** true
- **Langkah:**
  1. 6 kali POST /accounts/u04-p2-289580/topup dengan Enc(nominal); dekripsi saldo setelah setiap langkah

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah topup #1 (+100000) | 100000.00 | 100000.00000000 | 1.339e-09 | 1.339e-14 | true |
| saldo setelah topup #2 (+2500.75) | 102500.75 | 102500.75000000 | 3.201e-09 | 3.123e-14 | true |
| saldo setelah topup #3 (+0.5) | 102501.25 | 102501.25000000 | 3.667e-09 | 3.578e-14 | true |
| saldo setelah topup #4 (+33333.33) | 135834.58 | 135834.58000000 | 4.058e-09 | 2.988e-14 | true |
| saldo setelah topup #5 (+1) | 135835.58 | 135835.57999999 | 6.416e-09 | 4.723e-14 | true |
| saldo setelah topup #6 (+12345.67) | 148181.25 | 148181.25000000 | 2.969e-09 | 2.003e-14 | true |

### U05 (p1) — Transaksi dan riwayat

- **Masukan:** topup 100000; P002 x1 NONE (tanpa diskon); P003 x2 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P001 x2 COMBO (kombinasi (acuan spesifikasi: 22000))
- **Diharapkan:** Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar
- **Aktual:** 4 transaksi tercatat, metadata cocok: true, max e_abs 2.740e-05
- **Lulus:** true
- **Langkah:**
  1. Topup lalu 4 transaksi (POST /accounts/u05-p1-289580/transactions; product_id dan discount_code terbuka, kuantitas & metadata terenkripsi)
  2. GET /accounts/u05-p1-289580/transactions: 4 entri, metadata dibulatkan ke bilangan bulat terdekat (toleransi 0.25)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan P002 x1 NONE | 15000.00 | 14999.99998281 | 1.719e-05 | 1.146e-09 | true |
| saldo setelah transaksi #1 | 85000.00 | 85000.00001718 | 1.718e-05 | 2.021e-10 | true |
| tagihan P003 x2 DISC10 | 31500.00 | 31500.00002740 | 2.740e-05 | 8.698e-10 | true |
| saldo setelah transaksi #2 | 53500.00 | 53499.99998978 | 1.022e-05 | 1.910e-10 | true |
| tagihan P004 x1 FLAT500 | 8500.00 | 8500.00000928 | 9.283e-06 | 1.092e-09 | true |
| saldo setelah transaksi #3 | 45000.00 | 44999.99998050 | 1.950e-05 | 4.333e-10 | true |
| tagihan P001 x2 COMBO | 22000.00 | 21999.99999472 | 5.276e-06 | 2.398e-10 | true |
| saldo setelah transaksi #4 | 23000.00 | 22999.99998578 | 1.422e-05 | 6.184e-10 | true |
| riwayat #1 total (P002 x1 NONE) | 15000.00 | 14999.99998281 | 1.719e-05 | 1.146e-09 | true |
| riwayat #2 total (P003 x2 DISC10) | 31500.00 | 31500.00002740 | 2.740e-05 | 8.698e-10 | true |
| riwayat #3 total (P004 x1 FLAT500) | 8500.00 | 8500.00000928 | 9.283e-06 | 1.092e-09 | true |
| riwayat #4 total (P001 x2 COMBO) | 22000.00 | 21999.99999472 | 5.276e-06 | 2.398e-10 | true |

### U05 (p2) — Transaksi dan riwayat

- **Masukan:** topup 100000; P002 x1 NONE (tanpa diskon); P003 x2 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P001 x2 COMBO (kombinasi (acuan spesifikasi: 22000))
- **Diharapkan:** Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar
- **Aktual:** 4 transaksi tercatat, metadata cocok: true, max e_abs 7.742e-05
- **Lulus:** true
- **Langkah:**
  1. Topup lalu 4 transaksi (POST /accounts/u05-p2-289580/transactions; product_id dan discount_code terbuka, kuantitas & metadata terenkripsi)
  2. GET /accounts/u05-p2-289580/transactions: 4 entri, metadata dibulatkan ke bilangan bulat terdekat (toleransi 0.25)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan P002 x1 NONE | 15000.00 | 14999.99999127 | 8.725e-06 | 5.817e-10 | true |
| saldo setelah transaksi #1 | 85000.00 | 85000.00000873 | 8.726e-06 | 1.027e-10 | true |
| tagihan P003 x2 DISC10 | 31500.00 | 31499.99993783 | 6.217e-05 | 1.974e-09 | true |
| saldo setelah transaksi #2 | 53500.00 | 53500.00007089 | 7.089e-05 | 1.325e-09 | true |
| tagihan P004 x1 FLAT500 | 8500.00 | 8499.99999347 | 6.529e-06 | 7.681e-10 | true |
| saldo setelah transaksi #3 | 45000.00 | 45000.00007742 | 7.742e-05 | 1.720e-09 | true |
| tagihan P001 x2 COMBO | 22000.00 | 22000.00006126 | 6.126e-05 | 2.785e-09 | true |
| saldo setelah transaksi #4 | 23000.00 | 23000.00001616 | 1.616e-05 | 7.026e-10 | true |
| riwayat #1 total (P002 x1 NONE) | 15000.00 | 14999.99999127 | 8.725e-06 | 5.817e-10 | true |
| riwayat #2 total (P003 x2 DISC10) | 31500.00 | 31499.99993783 | 6.217e-05 | 1.974e-09 | true |
| riwayat #3 total (P004 x1 FLAT500) | 8500.00 | 8499.99999347 | 6.529e-06 | 7.681e-10 | true |
| riwayat #4 total (P001 x2 COMBO) | 22000.00 | 22000.00006126 | 6.126e-05 | 2.785e-09 | true |

### U06 (p1) — Saldo tidak mencukupi

- **Masukan:** topup 10000; beli P003 x1 NONE (tagihan di atas saldo)
- **Diharapkan:** Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi
- **Aktual:** transaksi diterima, saldo -7500.000033, negatif terdeteksi: true
- **Lulus:** true
- **Langkah:**
  1. POST transaksi diterima (201) meskipun tagihan 17500 > saldo 10000
  2. Klien mendekripsi saldo: -7500.000033 -> negatif terdeteksi: true (GUI menampilkan 'Saldo tidak mencukupi')

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan | 17500.00 | 17500.00003268 | 3.268e-05 | 1.867e-09 | true |
| saldo akhir | -7500.00 | -7500.00003267 | 3.267e-05 | 4.356e-09 | true |

### U06 (p2) — Saldo tidak mencukupi

- **Masukan:** topup 10000; beli P003 x1 NONE (tagihan di atas saldo)
- **Diharapkan:** Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi
- **Aktual:** transaksi diterima, saldo -7500.000047, negatif terdeteksi: true
- **Lulus:** true
- **Langkah:**
  1. POST transaksi diterima (201) meskipun tagihan 17500 > saldo 10000
  2. Klien mendekripsi saldo: -7500.000047 -> negatif terdeteksi: true (GUI menampilkan 'Saldo tidak mencukupi')

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan | 17500.00 | 17500.00004745 | 4.745e-05 | 2.711e-09 | true |
| saldo akhir | -7500.00 | -7500.00004745 | 4.745e-05 | 6.326e-09 | true |

### U07 (p1) — Batas kedalaman perkalian

- **Masukan:** x = 1.5 dikalikan berulang dengan Enc(1.5) (ciphertext x ciphertext + relin + rescale) sebanyak 3 kali; level maks 2
- **Diharapkan:** Perkalian ke-1..2 berhasil dalam toleransi; perkalian ke-3 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi
- **Aktual:** 2 perkalian berhasil dalam toleransi; perkalian ke-3: ditolak pustaka=true, hasil di luar toleransi=false
- **Lulus:** true
- **Langkah:**
  1. Enc(1.5): level 2, skala 2^40.0000
  2. perkalian #1 (mul + relin + rescale) -> level 1, skala 2^40.0000
  3. perkalian #2 (mul + relin + rescale) -> level 0, skala 2^40.0000
  4. perkalian #3 DITOLAK pustaka: ciphertext is exhausted: cannot Rescale: input Ciphertext level is too low

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| perkalian #1 (level 1) | 2.25 | 2.25000000 | 2.042e-09 | 9.076e-10 | true |
| perkalian #2 (level 0) | 3.38 | 3.37500000 | 2.799e-09 | 8.292e-10 | true |

> Tanpa bootstrapping, setiap perkalian+rescale menghabiskan satu level; profil p1 mendukung tepat 2 perkalian beruntun (tagihan butuh 2).

### U07 (p2) — Batas kedalaman perkalian

- **Masukan:** x = 1.5 dikalikan berulang dengan Enc(1.5) (ciphertext x ciphertext + relin + rescale) sebanyak 4 kali; level maks 3
- **Diharapkan:** Perkalian ke-1..3 berhasil dalam toleransi; perkalian ke-4 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi
- **Aktual:** 3 perkalian berhasil dalam toleransi; perkalian ke-4: ditolak pustaka=true, hasil di luar toleransi=false
- **Lulus:** true
- **Langkah:**
  1. Enc(1.5): level 3, skala 2^40.0000
  2. perkalian #1 (mul + relin + rescale) -> level 2, skala 2^40.0000
  3. perkalian #2 (mul + relin + rescale) -> level 1, skala 2^40.0000
  4. perkalian #3 (mul + relin + rescale) -> level 0, skala 2^40.0000
  5. perkalian #4 DITOLAK pustaka: ciphertext is exhausted: cannot Rescale: input Ciphertext level is too low

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| perkalian #1 (level 2) | 2.25 | 2.25000001 | 1.019e-08 | 4.531e-09 | true |
| perkalian #2 (level 1) | 3.38 | 3.37500002 | 1.591e-08 | 4.714e-09 | true |
| perkalian #3 (level 0) | 5.06 | 5.06250002 | 1.559e-08 | 3.080e-09 | true |

> Tanpa bootstrapping, setiap perkalian+rescale menghabiskan satu level; profil p2 mendukung tepat 3 perkalian beruntun (tagihan butuh 2).

### U08 (p1) — Muatan dan ciphertext tidak valid

- **Masukan:** JSON rusak, tipe salah, field tak dikenal, Base64 tidak valid, biner tak dapat dimuat, ciphertext profil lain, skala salah, secret key sebagai ciphertext; lalu ciphertext yang diubah 1 byte
- **Diharapkan:** Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah
- **Aktual:** a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 2.431e+31)
- **Lulus:** true
- **Langkah:**
  1. a1 JSON rusak -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  2. a2 tipe salah (angka) -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  3. a3 field tak dikenal (amount) -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  4. a4 field wajib hilang -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  5. b1 Base64 tidak valid -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  6. b2 Base64 kosong -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  7. c1 biner acak -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  8. c2 ciphertext terpotong -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  9. c3 ciphertext profil p2 -> HTTP 400 context_mismatch (diharapkan 400 context_mismatch) OK
  10. c4 skala 2^30 (konteks salah) -> HTTP 400 context_mismatch (diharapkan 400 context_mismatch) OK
  11. c5 secret key sebagai ciphertext -> HTTP 400 secret_key_rejected (diharapkan 400 secret_key_rejected) OK
  12. Ciphertext saldo byte-per-byte sama: true; jumlah riwayat 1 -> 1
  13. d: akun terpisah u08d-p1-289580, Enc(500) diubah 1 byte (koefisien) -> diterima server: true; saldo didekripsi 2.43098e+31 (acuan 1500)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah semua penolakan | -4000.00 | -3999.99999982 | 1.827e-07 | 4.566e-11 | true |

> Validasi format hanya memeriksa struktur, level, dan skala; perubahan isi ciphertext yang tetap valid tidak terdeteksi karena CKKS tidak menyediakan autentikasi/integritas (diperlukan MAC/tanda tangan di luar CKKS).

### U08 (p2) — Muatan dan ciphertext tidak valid

- **Masukan:** JSON rusak, tipe salah, field tak dikenal, Base64 tidak valid, biner tak dapat dimuat, ciphertext profil lain, skala salah, secret key sebagai ciphertext; lalu ciphertext yang diubah 1 byte
- **Diharapkan:** Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah
- **Aktual:** a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 4.184e+42)
- **Lulus:** true
- **Langkah:**
  1. a1 JSON rusak -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  2. a2 tipe salah (angka) -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  3. a3 field tak dikenal (amount) -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  4. a4 field wajib hilang -> HTTP 400 invalid_json (diharapkan 400 invalid_json) OK
  5. b1 Base64 tidak valid -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  6. b2 Base64 kosong -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  7. c1 biner acak -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  8. c2 ciphertext terpotong -> HTTP 400 invalid_payload (diharapkan 400 invalid_payload) OK
  9. c3 ciphertext profil p1 -> HTTP 400 context_mismatch (diharapkan 400 context_mismatch) OK
  10. c4 skala 2^30 (konteks salah) -> HTTP 400 context_mismatch (diharapkan 400 context_mismatch) OK
  11. c5 secret key sebagai ciphertext -> HTTP 400 secret_key_rejected (diharapkan 400 secret_key_rejected) OK
  12. Ciphertext saldo byte-per-byte sama: true; jumlah riwayat 1 -> 1
  13. d: akun terpisah u08d-p2-289580, Enc(500) diubah 1 byte (koefisien) -> diterima server: true; saldo didekripsi -4.18394e+42 (acuan 1500)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah semua penolakan | -4000.00 | -4000.00001109 | 1.109e-05 | 2.774e-09 | true |

> Validasi format hanya memeriksa struktur, level, dan skala; perubahan isi ciphertext yang tetap valid tidak terdeteksi karena CKKS tidak menyediakan autentikasi/integritas (diperlukan MAC/tanda tangan di luar CKKS).

### U09 (p1) — Kunci evaluasi berbeda

- **Masukan:** Evaluasi tagihan P001 x2 COMBO (acuan 22000) dengan pk akun A tetapi rlk dari pasangan kunci B
- **Diharapkan:** Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya)
- **Aktual:** terisolasi: -1.91736e+07 (e_abs 1.920e+07); via server: aktivasi diterima=true, total 5.50511e+06 (e_abs 5.483e+06)
- **Lulus:** true
- **Langkah:**
  1. Evaluasi terisolasi dengan rlk B: galat pustaka=false; hasil dekripsi sk A = -1.91736e+07 (e_abs 1.920e+07)
  2. Aktivasi server dengan pk A + rlk B: diterima=true (format valid tidak membuktikan pasangan kunci)
  3. Topup tetap benar (tanpa relinearization); transaksi P001 x2 COMBO -> total didekripsi 5.50511e+06

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| kontrol: rlk A | 22000.00 | 21999.99996780 | 3.220e-05 | 1.463e-09 | true |

> Lattigo tidak memverifikasi bahwa rlk berasal dari sk yang sama; hanya pemeriksaan di klien (validasi keyset sebelum aktivasi/impor) yang dapat mencegahnya.

### U09 (p2) — Kunci evaluasi berbeda

- **Masukan:** Evaluasi tagihan P001 x2 COMBO (acuan 22000) dengan pk akun A tetapi rlk dari pasangan kunci B
- **Diharapkan:** Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya)
- **Aktual:** terisolasi: 1.48132e+18 (e_abs 1.481e+18); via server: aktivasi diterima=true, total -1.7254e+19 (e_abs 1.725e+19)
- **Lulus:** true
- **Langkah:**
  1. Evaluasi terisolasi dengan rlk B: galat pustaka=false; hasil dekripsi sk A = 1.48132e+18 (e_abs 1.481e+18)
  2. Aktivasi server dengan pk A + rlk B: diterima=true (format valid tidak membuktikan pasangan kunci)
  3. Topup tetap benar (tanpa relinearization); transaksi P001 x2 COMBO -> total didekripsi -1.7254e+19

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| kontrol: rlk A | 22000.00 | 21999.99998650 | 1.350e-05 | 6.134e-10 | true |

> Lattigo tidak memverifikasi bahwa rlk berasal dari sk yang sama; hanya pemeriksaan di klien (validasi keyset sebelum aktivasi/impor) yang dapat mencegahnya.

### U10 (p1) — Akun belum aktif

- **Masukan:** user_id=u10-p1-289580 (tidak pernah diaktifkan)
- **Diharapkan:** CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404)
- **Aktual:** 4/4 panggilan mengembalikan 404 account_not_found
- **Lulus:** true
- **Langkah:**
  1. CheckBalance -> HTTP 404 account_not_found: account "u10-p1-289580" is not activated
  2. Topup -> HTTP 404 account_not_found: account "u10-p1-289580" is not activated
  3. Transact -> HTTP 404 account_not_found: account "u10-p1-289580" is not activated
  4. GetTransact -> HTTP 404 account_not_found: account "u10-p1-289580" is not activated

### U10 (p2) — Akun belum aktif

- **Masukan:** user_id=u10-p2-289580 (tidak pernah diaktifkan)
- **Diharapkan:** CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404)
- **Aktual:** 4/4 panggilan mengembalikan 404 account_not_found
- **Lulus:** true
- **Langkah:**
  1. CheckBalance -> HTTP 404 account_not_found: account "u10-p2-289580" is not activated
  2. Topup -> HTTP 404 account_not_found: account "u10-p2-289580" is not activated
  3. Transact -> HTTP 404 account_not_found: account "u10-p2-289580" is not activated
  4. GetTransact -> HTTP 404 account_not_found: account "u10-p2-289580" is not activated

### U11 (p1) — Batas nilai (overflow)

- **Masukan:** batas aman |x| <= q0/(2*skala) = 524288 (semua pola slot); penjaga klien 500000; nilai diturunkan ke level 0 lalu didekripsi
- **Diharapkan:** Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat
- **Aktual:** penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 4.76811e+08
- **Lulus:** true
- **Langkah:**
  1. Penjaga klien CheckRange(600000): value out of range: |value| must be finite and at most 500000
  2. skalar 400000 (slot 0), level 0 -> slot 0 didekripsi 400000 (benar)
  3. vektor penuh 400000 (4096 slot), level 0 -> slot 0 didekripsi 400000 (benar)
  4. skalar 600000 (slot 0), level 0 -> slot 0 didekripsi 600000 (benar)
  5. vektor penuh 600000 (4096 slot), level 0 -> slot 0 didekripsi -448576 (SALAH, tanpa galat)
  6. skalar 1e10 (slot 0), level 0 -> slot 0 didekripsi 4.76811e+08 (SALAH, tanpa galat)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| skalar 400000 (slot 0) pada level 0 | 400000.00 | 400000.00000000 | 3.260e-09 | 8.149e-15 | true |
| vektor penuh 400000 (4096 slot) pada level 0 | 400000.00 | 400000.00000000 | 4.075e-09 | 1.019e-14 | true |
| skalar 600000 (slot 0) pada level 0 | 600000.00 | 600000.00000000 | 2.328e-10 | 3.881e-16 | true |
| vektor penuh 600000 (4096 slot) pada level 0 | 600000.00 | -448575.99999999 | 1.049e+06 | 1.748e+00 | false |
| skalar 1e10 (slot 0) pada level 0 | 10000000000.00 | 476810794.04725504 | 9.523e+09 | 9.523e-01 | false |

> Overflow terjadi pada koefisien polinomial: |koefisien| >= q0/2 membungkus modulo q0 tanpa pesan galat. Untuk vektor penuh koefisien ke-0 = x*skala, sehingga batas 524288 berlaku umum; nilai di satu slot tersebar ke banyak koefisien (~x*skala*2/N) sehingga baru overflow jauh di atas batas. Klien memakai batas konservatif 500000 untuk saldo, nominal, dan subtotal.

### U11 (p2) — Batas nilai (overflow)

- **Masukan:** batas aman |x| <= q0/(2*skala) = 524288 (semua pola slot); penjaga klien 500000; nilai diturunkan ke level 0 lalu didekripsi
- **Diharapkan:** Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat
- **Aktual:** penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 1.23364e+08
- **Lulus:** true
- **Langkah:**
  1. Penjaga klien CheckRange(600000): value out of range: |value| must be finite and at most 500000
  2. skalar 400000 (slot 0), level 0 -> slot 0 didekripsi 400000 (benar)
  3. vektor penuh 400000 (8192 slot), level 0 -> slot 0 didekripsi 400000 (benar)
  4. skalar 600000 (slot 0), level 0 -> slot 0 didekripsi 600000 (benar)
  5. vektor penuh 600000 (8192 slot), level 0 -> slot 0 didekripsi -448576 (SALAH, tanpa galat)
  6. skalar 1e10 (slot 0), level 0 -> slot 0 didekripsi 1.23364e+08 (SALAH, tanpa galat)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| skalar 400000 (slot 0) pada level 0 | 400000.00 | 400000.00000000 | 0.000e+00 | 0.000e+00 | true |
| vektor penuh 400000 (8192 slot) pada level 0 | 400000.00 | 400000.00000000 | 6.985e-10 | 1.746e-15 | true |
| skalar 600000 (slot 0) pada level 0 | 600000.00 | 600000.00000000 | 6.985e-10 | 1.164e-15 | true |
| vektor penuh 600000 (8192 slot) pada level 0 | 600000.00 | -448575.99999991 | 1.049e+06 | 1.748e+00 | false |
| skalar 1e10 (slot 0) pada level 0 | 10000000000.00 | 123364421.84601450 | 9.877e+09 | 9.877e-01 | false |

> Overflow terjadi pada koefisien polinomial: |koefisien| >= q0/2 membungkus modulo q0 tanpa pesan galat. Untuk vektor penuh koefisien ke-0 = x*skala, sehingga batas 524288 berlaku umum; nilai di satu slot tersebar ke banyak koefisien (~x*skala*2/N) sehingga baru overflow jauh di atas batas. Klien memakai batas konservatif 500000 untuk saldo, nominal, dan subtotal.

### U12 (p1) — Permintaan serentak

- **Masukan:** saldo awal 20000; 10 topup 1000 dan 3 transaksi P005 x1 NONE dikirim bersamaan
- **Diharapkan:** Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang)
- **Aktual:** gagal 0, saldo 14999.999981, riwayat 3 entri
- **Lulus:** true
- **Langkah:**
  1. 13 permintaan paralel selesai, 0 gagal; server menyerialkan operasi per akun (mutex per user_id) dan menyimpan saldo+riwayat dalam satu transaksi SQL

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo akhir | 15000.00 | 14999.99998092 | 1.908e-05 | 1.272e-09 | true |

### U12 (p2) — Permintaan serentak

- **Masukan:** saldo awal 20000; 10 topup 1000 dan 3 transaksi P005 x1 NONE dikirim bersamaan
- **Diharapkan:** Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang)
- **Aktual:** gagal 0, saldo 15000.000006, riwayat 3 entri
- **Lulus:** true
- **Langkah:**
  1. 13 permintaan paralel selesai, 0 gagal; server menyerialkan operasi per akun (mutex per user_id) dan menyimpan saldo+riwayat dalam satu transaksi SQL

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo akhir | 15000.00 | 15000.00000577 | 5.769e-06 | 3.846e-10 | true |

## Contoh JSON

Contoh permintaan/respons (ciphertext dipotong, panjang aslinya dicatat) ada di `samples/`.
