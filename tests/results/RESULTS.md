# Hasil pengujian U01-U13 dan rangkaian transaksi

Dibuat otomatis oleh `go test -tags e2e ./tests/e2e/` pada 2026-12-04T22:22:35Z.

- Profil: p1, p2; pustaka github.com/tuneinsight/lattigo/v6 v6.2.0; Go go1.27.3-X:nodwarf5, linux/amd64
- Server: biner `cmd/server` sebagai proses terpisah, SQLite sementara; klien: `pkg/ckks` (kode yang sama dengan WASM di browser) di proses uji.
- **Toleransi galat uang (ditetapkan sebelum uji): e_abs <= 0.01**; metadata: |nilai - bulat| <= 0.25. Galat relatif e_rel = e_abs/|y| dan ditulis `n/a` bila y = 0.
- Acuan dihitung dengan `math/big` (rasional eksak); nilai aktual adalah hasil dekripsi **sebelum** pembulatan.
- Ringkasan: **26/26 skenario lulus**.

## Ringkasan

| ID | Profil | Kategori | Diharapkan | Aktual | Lulus |
|---|---|---|---|---|---|
| U01 | p1 | Aktivasi dan saldo awal | 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a) | saldo mentah -1.813747915e-09 (e_abs 1.814e-09, e_rel n/a) | ya |
| U01 | p2 | Aktivasi dan saldo awal | 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a) | saldo mentah 2.382534565e-09 (e_abs 2.383e-09, e_rel n/a) | ya |
| U02 | p1 | Persistensi kunci dan sesi | Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru | saldo 53000.000032, riwayat 1 entri (true), kunci sama: true | ya |
| U02 | p2 | Persistensi kunci dan sesi | Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru | saldo 53000.000021, riwayat 1 entri (true), kunci sama: true | ya |
| U03 | p1 | Isolasi antarpengguna | Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67 | A=12345.670000, B=-4500.000015; sk B pada ciphertext A -> 1.21461e+31 (salah, tanpa pesan galat) | ya |
| U03 | p2 | Isolasi antarpengguna | Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67 | A=12345.670000, B=-4500.000002; sk B pada ciphertext A -> 2.53075e+43 (salah, tanpa pesan galat) | ya |
| U04 | p1 | Topup berulang | Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01) | saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 2.910e-09 | ya |
| U04 | p2 | Topup berulang | Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01) | saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 5.908e-09 | ya |
| U05 | p1 | Transaksi dan riwayat | Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar | 4 transaksi tercatat, metadata cocok: true, max e_abs 6.097e-05 | ya |
| U05 | p2 | Transaksi dan riwayat | Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar | 4 transaksi tercatat, metadata cocok: true, max e_abs 2.710e-04 | ya |
| U06 | p1 | Saldo tidak mencukupi | Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi | transaksi diterima, saldo -7500.000020, negatif terdeteksi: true | ya |
| U06 | p2 | Saldo tidak mencukupi | Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi | transaksi diterima, saldo -7499.999979, negatif terdeteksi: true | ya |
| U07 | p1 | Batas kedalaman perkalian | Perkalian ke-1..2 berhasil dalam toleransi; perkalian ke-3 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi | 2 perkalian berhasil dalam toleransi; perkalian ke-3: ditolak pustaka=true, hasil di luar toleransi=false | ya |
| U07 | p2 | Batas kedalaman perkalian | Perkalian ke-1..3 berhasil dalam toleransi; perkalian ke-4 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi | 3 perkalian berhasil dalam toleransi; perkalian ke-4: ditolak pustaka=true, hasil di luar toleransi=false | ya |
| U08 | p1 | Muatan dan ciphertext tidak valid | Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah | a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 1.653e+31) | ya |
| U08 | p2 | Muatan dan ciphertext tidak valid | Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah | a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 2.028e+43) | ya |
| U09 | p1 | Kunci evaluasi berbeda | Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya) | terisolasi: -3.65215e+06 (e_abs 3.674e+06); via server: aktivasi diterima=true, total 5.70666e+06 (e_abs 5.685e+06) | ya |
| U09 | p2 | Kunci evaluasi berbeda | Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya) | terisolasi: -1.4617e+19 (e_abs 1.462e+19); via server: aktivasi diterima=true, total -3.29021e+19 (e_abs 3.290e+19) | ya |
| U10 | p1 | Akun belum aktif | CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404) | 4/4 panggilan mengembalikan 404 account_not_found | ya |
| U10 | p2 | Akun belum aktif | CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404) | 4/4 panggilan mengembalikan 404 account_not_found | ya |
| U11 | p1 | Batas nilai (overflow) | Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat | penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 4.76811e+08 | ya |
| U11 | p2 | Batas nilai (overflow) | Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat | penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 1.23364e+08 | ya |
| U12 | p1 | Permintaan serentak | Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang) | gagal 0, saldo 15000.000020, riwayat 3 entri | ya |
| U12 | p2 | Permintaan serentak | Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang) | gagal 0, saldo 15000.000016, riwayat 3 entri | ya |
| U13 | p1 | Transaksi batch (SIMD) | Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar | 2 entri riwayat, item keranjang cocok: true, max e_abs 2.478e-05 | ya |
| U13 | p2 | Transaksi batch (SIMD) | Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar | 2 entri riwayat, item keranjang cocok: true, max e_abs 4.614e-05 | ya |

## Rangkaian transaksi (>= 5 per profil)

Setiap perubahan saldo dibandingkan dengan acuan (`chains.csv`); total tagihan di `chains_totals.csv`.

| Profil | Rangkaian | Operasi | Topup | Tanpa diskon | Dengan diskon | max e_abs | max e_rel | Lulus |
|---|---|---|---|---|---|---|---|---|
| p1 | C1-campuran | 6 | 2 | 1 | 3 | 2.475e-05 | 1.141e-09 | ya |
| p1 | C2-desimal | 6 | 3 | 1 | 2 | 3.153e-05 | 4.443e-09 | ya |
| p1 | C3-nilai-besar | 5 | 2 | 1 | 2 | 1.919e-04 | 1.682e-08 | ya |
| p1 | C4-panjang | 20 | 10 | 0 | 10 | 2.058e-05 | 1.216e-09 | ya |
| p1 | C5-saldo-negatif | 5 | 2 | 1 | 2 | 7.801e-06 | 7.801e-09 | ya |
| p2 | C1-campuran | 6 | 2 | 1 | 3 | 1.209e-04 | 5.571e-09 | ya |
| p2 | C2-desimal | 6 | 3 | 1 | 2 | 1.365e-04 | 1.923e-08 | ya |
| p2 | C3-nilai-besar | 5 | 2 | 1 | 2 | 3.781e-05 | 1.198e-09 | ya |
| p2 | C4-panjang | 20 | 10 | 0 | 10 | 2.417e-05 | 3.347e-09 | ya |
| p2 | C5-saldo-negatif | 5 | 2 | 1 | 2 | 4.486e-05 | 4.486e-08 | ya |

## Detail skenario

### U01 (p1) — Aktivasi dan saldo awal

- **Masukan:** user_id=u01-p1-488299, saldo awal Enc(0)
- **Diharapkan:** 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a)
- **Aktual:** saldo mentah -1.813747915e-09 (e_abs 1.814e-09, e_rel n/a)
- **Lulus:** true
- **Langkah:**
  1. Klien membangkitkan sk, pk, rlk (p1) dan mengenkripsi 0; POST /accounts tanpa secret key -> 201
  2. GET /accounts/u01-p1-488299/balance -> ciphertext; dekripsi di klien

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo dari respons Activate | 0.00 | -0.00000000 | 1.814e-09 | n/a | true |
| saldo dari CheckBalance | 0.00 | -0.00000000 | 1.814e-09 | n/a | true |

### U01 (p2) — Aktivasi dan saldo awal

- **Masukan:** user_id=u01-p2-488299, saldo awal Enc(0)
- **Diharapkan:** 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a)
- **Aktual:** saldo mentah 2.382534565e-09 (e_abs 2.383e-09, e_rel n/a)
- **Lulus:** true
- **Langkah:**
  1. Klien membangkitkan sk, pk, rlk (p2) dan mengenkripsi 0; POST /accounts tanpa secret key -> 201
  2. GET /accounts/u01-p2-488299/balance -> ciphertext; dekripsi di klien

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo dari respons Activate | 0.00 | 0.00000000 | 2.383e-09 | n/a | true |
| saldo dari CheckBalance | 0.00 | 0.00000000 | 2.383e-09 | n/a | true |

### U02 (p1) — Persistensi kunci dan sesi

- **Masukan:** user_id=u02-p1-488299; topup 75000; beli P001 x2 COMBO; ekspor kunci ke metadata.json/secret.key/public.key/relin.key/galois-*.key
- **Diharapkan:** Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru
- **Aktual:** saldo 53000.000032, riwayat 1 entri (true), kunci sama: true
- **Lulus:** true
- **Langkah:**
  1. Aktivasi, topup 75000, transaksi P001 x2 COMBO; ekspor kunci ke berkas: keyset.json
  2. Server dihentikan (PID 823166) dan dijalankan ulang (PID 823653) dengan basis data SQLite yang sama
  3. Klien dijalankan ulang: kunci dimuat dari berkas (validasi pasangan kunci), tanpa keygen; public key identik: true
  4. CheckBalance dan GetTransact setelah restart; riwayat: 1 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah restart | 53000.00 | 53000.00003211 | 3.211e-05 | 6.059e-10 | true |
| total riwayat setelah restart | 22000.00 | 21999.99996789 | 3.211e-05 | 1.460e-09 | true |

### U02 (p2) — Persistensi kunci dan sesi

- **Masukan:** user_id=u02-p2-488299; topup 75000; beli P001 x2 COMBO; ekspor kunci ke metadata.json/secret.key/public.key/relin.key/galois-*.key
- **Diharapkan:** Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru
- **Aktual:** saldo 53000.000021, riwayat 1 entri (true), kunci sama: true
- **Lulus:** true
- **Langkah:**
  1. Aktivasi, topup 75000, transaksi P001 x2 COMBO; ekspor kunci ke berkas: keyset.json
  2. Server dihentikan (PID 823653) dan dijalankan ulang (PID 823691) dengan basis data SQLite yang sama
  3. Klien dijalankan ulang: kunci dimuat dari berkas (validasi pasangan kunci), tanpa keygen; public key identik: true
  4. CheckBalance dan GetTransact setelah restart; riwayat: 1 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah restart | 53000.00 | 53000.00002119 | 2.119e-05 | 3.997e-10 | true |
| total riwayat setelah restart | 22000.00 | 21999.99997882 | 2.118e-05 | 9.629e-10 | true |

### U03 (p1) — Isolasi antarpengguna

- **Masukan:** akun A=u03a-p1-488299 topup 12345.67; akun B=u03b-p1-488299 topup 500 lalu beli P005 x1
- **Diharapkan:** Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67
- **Aktual:** A=12345.670000, B=-4500.000015; sk B pada ciphertext A -> 1.21461e+31 (salah, tanpa pesan galat)
- **Lulus:** true
- **Langkah:**
  1. Dua akun dengan pasangan kunci berbeda; transaksi masing-masing
  2. Ciphertext saldo A didekripsi dengan sk B: hasil 1.21461e+31

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo A dengan sk A | 12345.67 | 12345.67000000 | 1.091e-10 | 8.834e-15 | true |
| saldo B dengan sk B | -4500.00 | -4500.00001488 | 1.488e-05 | 3.307e-09 | true |

> Dekripsi dengan kunci yang salah tidak menimbulkan galat dari pustaka; hasilnya angka acak (e_abs 1.215e+31 terhadap 12345.67).

### U03 (p2) — Isolasi antarpengguna

- **Masukan:** akun A=u03a-p2-488299 topup 12345.67; akun B=u03b-p2-488299 topup 500 lalu beli P005 x1
- **Diharapkan:** Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67
- **Aktual:** A=12345.670000, B=-4500.000002; sk B pada ciphertext A -> 2.53075e+43 (salah, tanpa pesan galat)
- **Lulus:** true
- **Langkah:**
  1. Dua akun dengan pasangan kunci berbeda; transaksi masing-masing
  2. Ciphertext saldo A didekripsi dengan sk B: hasil 2.53075e+43

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo A dengan sk A | 12345.67 | 12345.67000000 | 1.763e-09 | 1.428e-13 | true |
| saldo B dengan sk B | -4500.00 | -4500.00000155 | 1.548e-06 | 3.441e-10 | true |

> Dekripsi dengan kunci yang salah tidak menimbulkan galat dari pustaka; hasilnya angka acak (e_abs 2.531e+43 terhadap 12345.67).

### U04 (p1) — Topup berulang

- **Masukan:** topup berturut-turut: 100000, 2500.75, 0.5, 33333.33, 1, 12345.67
- **Diharapkan:** Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01)
- **Aktual:** saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 2.910e-09
- **Lulus:** true
- **Langkah:**
  1. 6 kali POST /accounts/u04-p1-488299/topup dengan Enc(nominal); dekripsi saldo setelah setiap langkah

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah topup #1 (+100000) | 100000.00 | 100000.00000000 | 2.037e-09 | 2.037e-14 | true |
| saldo setelah topup #2 (+2500.75) | 102500.75 | 102500.75000000 | 1.775e-09 | 1.732e-14 | true |
| saldo setelah topup #3 (+0.5) | 102501.25 | 102501.25000000 | 1.630e-09 | 1.590e-14 | true |
| saldo setelah topup #4 (+33333.33) | 135834.58 | 135834.58000000 | 1.730e-09 | 1.274e-14 | true |
| saldo setelah topup #5 (+1) | 135835.58 | 135835.58000000 | 2.865e-09 | 2.109e-14 | true |
| saldo setelah topup #6 (+12345.67) | 148181.25 | 148181.25000000 | 2.910e-09 | 1.964e-14 | true |

### U04 (p2) — Topup berulang

- **Masukan:** topup berturut-turut: 100000, 2500.75, 0.5, 33333.33, 1, 12345.67
- **Diharapkan:** Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01)
- **Aktual:** saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 5.908e-09
- **Lulus:** true
- **Langkah:**
  1. 6 kali POST /accounts/u04-p2-488299/topup dengan Enc(nominal); dekripsi saldo setelah setiap langkah

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah topup #1 (+100000) | 100000.00 | 100000.00000000 | 2.445e-09 | 2.445e-14 | true |
| saldo setelah topup #2 (+2500.75) | 102500.75 | 102500.75000000 | 3.114e-09 | 3.038e-14 | true |
| saldo setelah topup #3 (+0.5) | 102501.25 | 102501.24999999 | 5.908e-09 | 5.764e-14 | true |
| saldo setelah topup #4 (+33333.33) | 135834.58 | 135834.58000000 | 4.058e-09 | 2.988e-14 | true |
| saldo setelah topup #5 (+1) | 135835.58 | 135835.57999999 | 5.746e-09 | 4.230e-14 | true |
| saldo setelah topup #6 (+12345.67) | 148181.25 | 148181.25000000 | 3.260e-09 | 2.200e-14 | true |

### U05 (p1) — Transaksi dan riwayat

- **Masukan:** topup 100000; P002 x1 NONE (tanpa diskon); P003 x2 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P001 x2 COMBO (kombinasi (acuan spesifikasi: 22000))
- **Diharapkan:** Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar
- **Aktual:** 4 transaksi tercatat, metadata cocok: true, max e_abs 6.097e-05
- **Lulus:** true
- **Langkah:**
  1. Topup lalu 4 transaksi (POST /accounts/u05-p1-488299/transactions; product_id dan discount_code terbuka, kuantitas & metadata terenkripsi)
  2. GET /accounts/u05-p1-488299/transactions: 4 entri, metadata dibulatkan ke bilangan bulat terdekat (toleransi 0.25)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan P002 x1 NONE | 15000.00 | 14999.99997815 | 2.185e-05 | 1.456e-09 | true |
| saldo setelah transaksi #1 | 85000.00 | 85000.00002185 | 2.185e-05 | 2.570e-10 | true |
| tagihan P003 x2 DISC10 | 31500.00 | 31500.00004971 | 4.971e-05 | 1.578e-09 | true |
| saldo setelah transaksi #2 | 53500.00 | 53499.99997213 | 2.787e-05 | 5.209e-10 | true |
| tagihan P004 x1 FLAT500 | 8500.00 | 8500.00003310 | 3.310e-05 | 3.894e-09 | true |
| saldo setelah transaksi #3 | 45000.00 | 44999.99993903 | 6.097e-05 | 1.355e-09 | true |
| tagihan P001 x2 COMBO | 22000.00 | 21999.99997299 | 2.701e-05 | 1.228e-09 | true |
| saldo setelah transaksi #4 | 23000.00 | 22999.99996605 | 3.395e-05 | 1.476e-09 | true |
| riwayat #1 total (P002 x1 NONE) | 15000.00 | 14999.99997815 | 2.185e-05 | 1.456e-09 | true |
| riwayat #2 total (P003 x2 DISC10) | 31500.00 | 31500.00004971 | 4.971e-05 | 1.578e-09 | true |
| riwayat #3 total (P004 x1 FLAT500) | 8500.00 | 8500.00003310 | 3.310e-05 | 3.894e-09 | true |
| riwayat #4 total (P001 x2 COMBO) | 22000.00 | 21999.99997299 | 2.701e-05 | 1.228e-09 | true |

### U05 (p2) — Transaksi dan riwayat

- **Masukan:** topup 100000; P002 x1 NONE (tanpa diskon); P003 x2 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P001 x2 COMBO (kombinasi (acuan spesifikasi: 22000))
- **Diharapkan:** Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar
- **Aktual:** 4 transaksi tercatat, metadata cocok: true, max e_abs 2.710e-04
- **Lulus:** true
- **Langkah:**
  1. Topup lalu 4 transaksi (POST /accounts/u05-p2-488299/transactions; product_id dan discount_code terbuka, kuantitas & metadata terenkripsi)
  2. GET /accounts/u05-p2-488299/transactions: 4 entri, metadata dibulatkan ke bilangan bulat terdekat (toleransi 0.25)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan P002 x1 NONE | 15000.00 | 15000.00009319 | 9.319e-05 | 6.213e-09 | true |
| saldo setelah transaksi #1 | 85000.00 | 84999.99990681 | 9.319e-05 | 1.096e-09 | true |
| tagihan P003 x2 DISC10 | 31500.00 | 31500.00006988 | 6.988e-05 | 2.218e-09 | true |
| saldo setelah transaksi #2 | 53500.00 | 53499.99983693 | 1.631e-04 | 3.048e-09 | true |
| tagihan P004 x1 FLAT500 | 8500.00 | 8500.00003349 | 3.349e-05 | 3.940e-09 | true |
| saldo setelah transaksi #3 | 45000.00 | 44999.99980344 | 1.966e-04 | 4.368e-09 | true |
| tagihan P001 x2 COMBO | 22000.00 | 22000.00007445 | 7.445e-05 | 3.384e-09 | true |
| saldo setelah transaksi #4 | 23000.00 | 22999.99972899 | 2.710e-04 | 1.178e-08 | true |
| riwayat #1 total (P002 x1 NONE) | 15000.00 | 15000.00009319 | 9.319e-05 | 6.213e-09 | true |
| riwayat #2 total (P003 x2 DISC10) | 31500.00 | 31500.00006988 | 6.988e-05 | 2.218e-09 | true |
| riwayat #3 total (P004 x1 FLAT500) | 8500.00 | 8500.00003349 | 3.349e-05 | 3.940e-09 | true |
| riwayat #4 total (P001 x2 COMBO) | 22000.00 | 22000.00007445 | 7.445e-05 | 3.384e-09 | true |

### U06 (p1) — Saldo tidak mencukupi

- **Masukan:** topup 10000; beli P003 x1 NONE (tagihan di atas saldo)
- **Diharapkan:** Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi
- **Aktual:** transaksi diterima, saldo -7500.000020, negatif terdeteksi: true
- **Lulus:** true
- **Langkah:**
  1. POST transaksi diterima (201) meskipun tagihan 17500 > saldo 10000
  2. Klien mendekripsi saldo: -7500.000020 -> negatif terdeteksi: true (GUI menampilkan 'Saldo tidak mencukupi')

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan | 17500.00 | 17500.00001995 | 1.995e-05 | 1.140e-09 | true |
| saldo akhir | -7500.00 | -7500.00001995 | 1.995e-05 | 2.659e-09 | true |

### U06 (p2) — Saldo tidak mencukupi

- **Masukan:** topup 10000; beli P003 x1 NONE (tagihan di atas saldo)
- **Diharapkan:** Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi
- **Aktual:** transaksi diterima, saldo -7499.999979, negatif terdeteksi: true
- **Lulus:** true
- **Langkah:**
  1. POST transaksi diterima (201) meskipun tagihan 17500 > saldo 10000
  2. Klien mendekripsi saldo: -7499.999979 -> negatif terdeteksi: true (GUI menampilkan 'Saldo tidak mencukupi')

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan | 17500.00 | 17499.99997893 | 2.107e-05 | 1.204e-09 | true |
| saldo akhir | -7500.00 | -7499.99997894 | 2.106e-05 | 2.808e-09 | true |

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
| perkalian #1 (level 1) | 2.25 | 2.25000000 | 5.266e-10 | 2.341e-10 | true |
| perkalian #2 (level 0) | 3.38 | 3.37500000 | 1.610e-09 | 4.770e-10 | true |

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
| perkalian #1 (level 2) | 2.25 | 2.25000001 | 1.124e-08 | 4.995e-09 | true |
| perkalian #2 (level 1) | 3.38 | 3.37500001 | 8.100e-09 | 2.400e-09 | true |
| perkalian #3 (level 0) | 5.06 | 5.06250002 | 1.917e-08 | 3.786e-09 | true |

> Tanpa bootstrapping, setiap perkalian+rescale menghabiskan satu level; profil p2 mendukung tepat 3 perkalian beruntun (tagihan butuh 2).

### U08 (p1) — Muatan dan ciphertext tidak valid

- **Masukan:** JSON rusak, tipe salah, field tak dikenal, Base64 tidak valid, biner tak dapat dimuat, ciphertext profil lain, skala salah, secret key sebagai ciphertext; lalu ciphertext yang diubah 1 byte
- **Diharapkan:** Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah
- **Aktual:** a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 1.653e+31)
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
  13. d: akun terpisah u08d-p1-488299, Enc(500) diubah 1 byte (koefisien) -> diterima server: true; saldo didekripsi 1.65339e+31 (acuan 1500)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah semua penolakan | -4000.00 | -3999.99998890 | 1.110e-05 | 2.776e-09 | true |

> Validasi format hanya memeriksa struktur, level, dan skala; perubahan isi ciphertext yang tetap valid tidak terdeteksi karena CKKS tidak menyediakan autentikasi/integritas (diperlukan MAC/tanda tangan di luar CKKS).

### U08 (p2) — Muatan dan ciphertext tidak valid

- **Masukan:** JSON rusak, tipe salah, field tak dikenal, Base64 tidak valid, biner tak dapat dimuat, ciphertext profil lain, skala salah, secret key sebagai ciphertext; lalu ciphertext yang diubah 1 byte
- **Diharapkan:** Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah
- **Aktual:** a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 2.028e+43)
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
  13. d: akun terpisah u08d-p2-488299, Enc(500) diubah 1 byte (koefisien) -> diterima server: true; saldo didekripsi -2.02837e+43 (acuan 1500)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah semua penolakan | -4000.00 | -4000.00003007 | 3.007e-05 | 7.517e-09 | true |

> Validasi format hanya memeriksa struktur, level, dan skala; perubahan isi ciphertext yang tetap valid tidak terdeteksi karena CKKS tidak menyediakan autentikasi/integritas (diperlukan MAC/tanda tangan di luar CKKS).

### U09 (p1) — Kunci evaluasi berbeda

- **Masukan:** Evaluasi tagihan P001 x2 COMBO (acuan 22000) dengan pk akun A tetapi rlk dari pasangan kunci B
- **Diharapkan:** Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya)
- **Aktual:** terisolasi: -3.65215e+06 (e_abs 3.674e+06); via server: aktivasi diterima=true, total 5.70666e+06 (e_abs 5.685e+06)
- **Lulus:** true
- **Langkah:**
  1. Evaluasi terisolasi dengan rlk B: galat pustaka=false; hasil dekripsi sk A = -3.65215e+06 (e_abs 3.674e+06)
  2. Aktivasi server dengan pk A + rlk B: diterima=true (format valid tidak membuktikan pasangan kunci)
  3. Topup tetap benar (tanpa relinearization); transaksi P001 x2 COMBO -> total didekripsi 5.70666e+06

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| kontrol: rlk A | 22000.00 | 21999.99998535 | 1.465e-05 | 6.657e-10 | true |

> Lattigo tidak memverifikasi bahwa rlk berasal dari sk yang sama; hanya pemeriksaan di klien (validasi keyset sebelum aktivasi/impor) yang dapat mencegahnya.

### U09 (p2) — Kunci evaluasi berbeda

- **Masukan:** Evaluasi tagihan P001 x2 COMBO (acuan 22000) dengan pk akun A tetapi rlk dari pasangan kunci B
- **Diharapkan:** Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya)
- **Aktual:** terisolasi: -1.4617e+19 (e_abs 1.462e+19); via server: aktivasi diterima=true, total -3.29021e+19 (e_abs 3.290e+19)
- **Lulus:** true
- **Langkah:**
  1. Evaluasi terisolasi dengan rlk B: galat pustaka=false; hasil dekripsi sk A = -1.4617e+19 (e_abs 1.462e+19)
  2. Aktivasi server dengan pk A + rlk B: diterima=true (format valid tidak membuktikan pasangan kunci)
  3. Topup tetap benar (tanpa relinearization); transaksi P001 x2 COMBO -> total didekripsi -3.29021e+19

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| kontrol: rlk A | 22000.00 | 22000.00001010 | 1.010e-05 | 4.589e-10 | true |

> Lattigo tidak memverifikasi bahwa rlk berasal dari sk yang sama; hanya pemeriksaan di klien (validasi keyset sebelum aktivasi/impor) yang dapat mencegahnya.

### U10 (p1) — Akun belum aktif

- **Masukan:** user_id=u10-p1-488299 (tidak pernah diaktifkan)
- **Diharapkan:** CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404)
- **Aktual:** 4/4 panggilan mengembalikan 404 account_not_found
- **Lulus:** true
- **Langkah:**
  1. CheckBalance -> HTTP 404 account_not_found: account "u10-p1-488299" is not activated
  2. Topup -> HTTP 404 account_not_found: account "u10-p1-488299" is not activated
  3. Transact -> HTTP 404 account_not_found: account "u10-p1-488299" is not activated
  4. GetTransact -> HTTP 404 account_not_found: account "u10-p1-488299" is not activated

### U10 (p2) — Akun belum aktif

- **Masukan:** user_id=u10-p2-488299 (tidak pernah diaktifkan)
- **Diharapkan:** CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404)
- **Aktual:** 4/4 panggilan mengembalikan 404 account_not_found
- **Lulus:** true
- **Langkah:**
  1. CheckBalance -> HTTP 404 account_not_found: account "u10-p2-488299" is not activated
  2. Topup -> HTTP 404 account_not_found: account "u10-p2-488299" is not activated
  3. Transact -> HTTP 404 account_not_found: account "u10-p2-488299" is not activated
  4. GetTransact -> HTTP 404 account_not_found: account "u10-p2-488299" is not activated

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
| skalar 400000 (slot 0) pada level 0 | 400000.00 | 400000.00000000 | 1.222e-09 | 3.056e-15 | true |
| vektor penuh 400000 (4096 slot) pada level 0 | 400000.00 | 400000.00000000 | 6.985e-10 | 1.746e-15 | true |
| skalar 600000 (slot 0) pada level 0 | 600000.00 | 600000.00000000 | 3.842e-09 | 6.403e-15 | true |
| vektor penuh 600000 (4096 slot) pada level 0 | 600000.00 | -448575.99999998 | 1.049e+06 | 1.748e+00 | false |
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
| skalar 400000 (slot 0) pada level 0 | 400000.00 | 400000.00000000 | 1.979e-09 | 4.948e-15 | true |
| vektor penuh 400000 (8192 slot) pada level 0 | 400000.00 | 400000.00000000 | 6.985e-10 | 1.746e-15 | true |
| skalar 600000 (slot 0) pada level 0 | 600000.00 | 600000.00000000 | 1.164e-09 | 1.940e-15 | true |
| vektor penuh 600000 (8192 slot) pada level 0 | 600000.00 | -448575.99999990 | 1.049e+06 | 1.748e+00 | false |
| skalar 1e10 (slot 0) pada level 0 | 10000000000.00 | 123364421.84601450 | 9.877e+09 | 9.877e-01 | false |

> Overflow terjadi pada koefisien polinomial: |koefisien| >= q0/2 membungkus modulo q0 tanpa pesan galat. Untuk vektor penuh koefisien ke-0 = x*skala, sehingga batas 524288 berlaku umum; nilai di satu slot tersebar ke banyak koefisien (~x*skala*2/N) sehingga baru overflow jauh di atas batas. Klien memakai batas konservatif 500000 untuk saldo, nominal, dan subtotal.

### U12 (p1) — Permintaan serentak

- **Masukan:** saldo awal 20000; 10 topup 1000 dan 3 transaksi P005 x1 NONE dikirim bersamaan
- **Diharapkan:** Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang)
- **Aktual:** gagal 0, saldo 15000.000020, riwayat 3 entri
- **Lulus:** true
- **Langkah:**
  1. 13 permintaan paralel selesai, 0 gagal; server menyerialkan operasi per akun (mutex per user_id) dan menyimpan saldo+riwayat dalam satu transaksi SQL

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo akhir | 15000.00 | 15000.00002003 | 2.003e-05 | 1.335e-09 | true |

### U12 (p2) — Permintaan serentak

- **Masukan:** saldo awal 20000; 10 topup 1000 dan 3 transaksi P005 x1 NONE dikirim bersamaan
- **Diharapkan:** Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang)
- **Aktual:** gagal 0, saldo 15000.000016, riwayat 3 entri
- **Lulus:** true
- **Langkah:**
  1. 13 permintaan paralel selesai, 0 gagal; server menyerialkan operasi per akun (mutex per user_id) dan menyimpan saldo+riwayat dalam satu transaksi SQL

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo akhir | 15000.00 | 15000.00001623 | 1.623e-05 | 1.082e-09 | true |

### U13 (p1) — Transaksi batch (SIMD)

- **Masukan:** topup 200000; keranjang: P001 x2 COMBO (kombinasi); P002 x1 NONE (tanpa diskon); P003 x3 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P005 x4 NONE (tanpa diskon); lalu P001 x1 COMBO tunggal
- **Diharapkan:** Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar
- **Aktual:** 2 entri riwayat, item keranjang cocok: true, max e_abs 2.478e-05
- **Lulus:** true
- **Langkah:**
  1. POST /accounts/u13-p1-488299/transactions/batch: 5 item terbuka (product_id, discount_code), kuantitas dalam satu ciphertext vektor, metadata satu log transaksi
  2. POST /accounts/u13-p1-488299/transactions: P001 x1 COMBO setelah keranjang
  3. GET /accounts/u13-p1-488299/transactions: 2 entri; entri keranjang memuat 5 item

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| total keranjang (5 item) | 112750.00 | 112749.99999663 | 3.368e-06 | 2.987e-11 | true |
| saldo setelah keranjang | 87250.00 | 87250.00000337 | 3.366e-06 | 3.858e-11 | true |
| saldo setelah transaksi tunggal | 76500.00 | 76500.00002478 | 2.478e-05 | 3.239e-10 | true |
| riwayat: total keranjang | 112750.00 | 112749.99999663 | 3.368e-06 | 2.987e-11 | true |

### U13 (p2) — Transaksi batch (SIMD)

- **Masukan:** topup 200000; keranjang: P001 x2 COMBO (kombinasi); P002 x1 NONE (tanpa diskon); P003 x3 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P005 x4 NONE (tanpa diskon); lalu P001 x1 COMBO tunggal
- **Diharapkan:** Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar
- **Aktual:** 2 entri riwayat, item keranjang cocok: true, max e_abs 4.614e-05
- **Lulus:** true
- **Langkah:**
  1. POST /accounts/u13-p2-488299/transactions/batch: 5 item terbuka (product_id, discount_code), kuantitas dalam satu ciphertext vektor, metadata satu log transaksi
  2. POST /accounts/u13-p2-488299/transactions: P001 x1 COMBO setelah keranjang
  3. GET /accounts/u13-p2-488299/transactions: 2 entri; entri keranjang memuat 5 item

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| total keranjang (5 item) | 112750.00 | 112749.99997251 | 2.749e-05 | 2.438e-10 | true |
| saldo setelah keranjang | 87250.00 | 87250.00002749 | 2.749e-05 | 3.151e-10 | true |
| saldo setelah transaksi tunggal | 76500.00 | 76500.00004614 | 4.614e-05 | 6.031e-10 | true |
| riwayat: total keranjang | 112750.00 | 112749.99997251 | 2.749e-05 | 2.438e-10 | true |

## Contoh JSON

Contoh permintaan/respons (ciphertext dipotong, panjang aslinya dicatat) ada di `samples/`.
