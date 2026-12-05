# Hasil pengujian U01-U14 dan rangkaian transaksi

Dibuat otomatis oleh `go test -tags e2e ./tests/e2e/` pada 2026-12-05T00:52:45Z.

- Profil: p1, p2; pustaka github.com/tuneinsight/lattigo/v6 v6.2.0; Go go1.27.3-X:nodwarf5, linux/amd64
- Server: biner `cmd/server` sebagai proses terpisah, SQLite sementara; klien: `pkg/ckks` (kode yang sama dengan WASM di browser) di proses uji.
- **Toleransi galat uang (ditetapkan sebelum uji): e_abs <= 0.01**; metadata: |nilai - bulat| <= 0.25. Galat relatif e_rel = e_abs/|y| dan ditulis `n/a` bila y = 0.
- Acuan dihitung dengan `math/big` (rasional eksak); nilai aktual adalah hasil dekripsi **sebelum** pembulatan.
- Ringkasan: **28/28 skenario lulus**.

## Ringkasan

| ID | Profil | Kategori | Diharapkan | Aktual | Lulus |
|---|---|---|---|---|---|
| U01 | p1 | Aktivasi dan saldo awal | 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a) | saldo mentah 4.424935763e-11 (e_abs 4.425e-11, e_rel n/a) | ya |
| U01 | p2 | Aktivasi dan saldo awal | 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a) | saldo mentah -1.45447917e-09 (e_abs 1.454e-09, e_rel n/a) | ya |
| U02 | p1 | Persistensi kunci dan sesi | Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru | saldo 53000.000007, riwayat 1 entri (true), kunci sama: true | ya |
| U02 | p2 | Persistensi kunci dan sesi | Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru | saldo 53000.000102, riwayat 1 entri (true), kunci sama: true | ya |
| U03 | p1 | Isolasi antarpengguna | Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67 | A=12345.670000, B=-4500.000009; sk B pada ciphertext A -> 2.14412e+31 (salah, tanpa pesan galat) | ya |
| U03 | p2 | Isolasi antarpengguna | Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67 | A=12345.670000, B=-4500.000028; sk B pada ciphertext A -> -5.78817e+43 (salah, tanpa pesan galat) | ya |
| U04 | p1 | Topup berulang | Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01) | saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 4.149e-09 | ya |
| U04 | p2 | Topup berulang | Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01) | saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 2.781e-09 | ya |
| U05 | p1 | Transaksi dan riwayat | Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar | 4 transaksi tercatat, metadata cocok: true, max e_abs 6.390e-05 | ya |
| U05 | p2 | Transaksi dan riwayat | Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar | 4 transaksi tercatat, metadata cocok: true, max e_abs 5.709e-05 | ya |
| U06 | p1 | Saldo tidak mencukupi | Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi | transaksi diterima, saldo -7500.000014, negatif terdeteksi: true | ya |
| U06 | p2 | Saldo tidak mencukupi | Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi | transaksi diterima, saldo -7500.000078, negatif terdeteksi: true | ya |
| U07 | p1 | Batas kedalaman perkalian | Perkalian ke-1..2 berhasil dalam toleransi; perkalian ke-3 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi | 2 perkalian berhasil dalam toleransi; perkalian ke-3: ditolak pustaka=true, hasil di luar toleransi=false | ya |
| U07 | p2 | Batas kedalaman perkalian | Perkalian ke-1..3 berhasil dalam toleransi; perkalian ke-4 melewati kapasitas: pustaka menolak rescale atau hasil di luar toleransi | 3 perkalian berhasil dalam toleransi; perkalian ke-4: ditolak pustaka=true, hasil di luar toleransi=false | ya |
| U08 | p1 | Muatan dan ciphertext tidak valid | Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah | a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 3.273e+31) | ya |
| U08 | p2 | Muatan dan ciphertext tidak valid | Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah | a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 5.163e+42) | ya |
| U09 | p1 | Kunci evaluasi berbeda | Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya) | terisolasi: -1.00372e+07 (e_abs 1.006e+07); via server: aktivasi diterima=true, total 9.68449e+06 (e_abs 9.662e+06) | ya |
| U09 | p2 | Kunci evaluasi berbeda | Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya) | terisolasi: 3.43008e+19 (e_abs 3.430e+19); via server: aktivasi diterima=true, total -1.11832e+19 (e_abs 1.118e+19) | ya |
| U10 | p1 | Akun belum aktif | CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404) | 4/4 panggilan mengembalikan 404 account_not_found | ya |
| U10 | p2 | Akun belum aktif | CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404) | 4/4 panggilan mengembalikan 404 account_not_found | ya |
| U11 | p1 | Batas nilai (overflow) | Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat | penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 4.76811e+08 | ya |
| U11 | p2 | Batas nilai (overflow) | Penjaga klien menolak > batas; di bawah batas hasil benar; di atas batas (vektor penuh 600000, skalar 1e10) hasil salah TANPA pesan galat | penjaga menolak: true; vektor penuh 600000 -> -448576; skalar 1e10 -> 1.23364e+08 | ya |
| U12 | p1 | Permintaan serentak | Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang) | gagal 0, saldo 15000.000042, riwayat 3 entri | ya |
| U12 | p2 | Permintaan serentak | Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang) | gagal 0, saldo 14999.999869, riwayat 3 entri | ya |
| U13 | p1 | Transaksi batch (SIMD) | Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar | 2 entri riwayat, item keranjang cocok: true, max e_abs 7.257e-05 | ya |
| U13 | p2 | Transaksi batch (SIMD) | Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar | 2 entri riwayat, item keranjang cocok: true, max e_abs 1.730e-04 | ya |
| U14 | p1 | Transaksi batch per ukuran keranjang | Untuk setiap ukuran: total keranjang dan saldo slot 0 sesuai acuan (e_abs <= 0.01), sama baiknya dengan pembelian satu per satu; riwayat batch berisi satu entri dengan semua baris berurutan | 4 keranjang, semua sesuai acuan dan riwayat cocok: true; max e_abs batch 1.658e-04 | ya |
| U14 | p2 | Transaksi batch per ukuran keranjang | Untuk setiap ukuran: total keranjang dan saldo slot 0 sesuai acuan (e_abs <= 0.01), sama baiknya dengan pembelian satu per satu; riwayat batch berisi satu entri dengan semua baris berurutan | 4 keranjang, semua sesuai acuan dan riwayat cocok: true; max e_abs batch 7.114e-04 | ya |

## Rangkaian transaksi (>= 5 per profil)

Setiap perubahan saldo dibandingkan dengan acuan (`chains.csv`); total tagihan di `chains_totals.csv`.

| Profil | Rangkaian | Operasi | Topup | Tanpa diskon | Dengan diskon | max e_abs | max e_rel | Lulus |
|---|---|---|---|---|---|---|---|---|
| p1 | C1-campuran | 6 | 2 | 1 | 3 | 1.230e-04 | 5.667e-09 | ya |
| p1 | C2-desimal | 6 | 3 | 1 | 2 | 4.647e-05 | 6.548e-09 | ya |
| p1 | C3-nilai-besar | 5 | 2 | 1 | 2 | 1.120e-04 | 5.705e-09 | ya |
| p1 | C4-panjang | 20 | 10 | 0 | 10 | 2.433e-05 | 5.343e-09 | ya |
| p1 | C5-saldo-negatif | 5 | 2 | 1 | 2 | 4.866e-06 | 9.578e-10 | ya |
| p2 | C1-campuran | 6 | 2 | 1 | 3 | 6.368e-05 | 2.001e-09 | ya |
| p2 | C2-desimal | 6 | 3 | 1 | 2 | 1.568e-05 | 4.824e-10 | ya |
| p2 | C3-nilai-besar | 5 | 2 | 1 | 2 | 7.586e-04 | 8.320e-08 | ya |
| p2 | C4-panjang | 20 | 10 | 0 | 10 | 1.227e-05 | 1.187e-09 | ya |
| p2 | C5-saldo-negatif | 5 | 2 | 1 | 2 | 8.037e-05 | 2.278e-08 | ya |

## Transaksi batch per ukuran keranjang (U14)

Setiap keranjang dibeli dua kali dari saldo awal yang sama, masing-masing dengan akun baru: sekali sebagai **batch** (satu ciphertext kuantitas, `POST .../transactions/batch`) dan sekali **satu per satu** (satu `POST .../transactions` per baris; totalnya = jumlah tagihan terdekripsi). Lebar InnerSum = pangkat dua terkecil >= jumlah baris; keranjang 3 baris menjumlahkan 4 slot, satu di antaranya tidak terpakai. Data mentah: `batch.csv`.

| Profil | Keranjang | Baris | Lebar InnerSum | Diskon | Acuan total | e_abs total batch | e_abs total satu per satu | e_abs saldo batch | e_abs saldo satu per satu | Riwayat batch cocok | Lulus |
|---|---|---|---|---|---|---|---|---|---|---|---|
| p1 | K2 | 2 | 2 | COMBO, NONE | 56000.00 | 1.720e-05 | 4.695e-05 | 1.720e-05 | 4.695e-05 | true | ya |
| p1 | K3 | 3 | 4 | DISC10, FLAT500, NONE | 81000.00 | 1.894e-05 | 6.887e-05 | 1.893e-05 | 6.887e-05 | true | ya |
| p1 | K4 | 4 | 4 | COMBO, FLAT500, DISC10, NONE | 141000.00 | 1.658e-04 | 9.058e-06 | 1.658e-04 | 9.057e-06 | true | ya |
| p1 | K8 | 8 | 8 | NONE, COMBO, DISC10, FLAT500 | 359000.00 | 5.569e-05 | 2.185e-04 | 5.570e-05 | 2.185e-04 | true | ya |
| p2 | K2 | 2 | 2 | COMBO, NONE | 56000.00 | 8.860e-05 | 4.241e-05 | 8.861e-05 | 4.241e-05 | true | ya |
| p2 | K3 | 3 | 4 | DISC10, FLAT500, NONE | 81000.00 | 7.698e-05 | 3.813e-05 | 7.698e-05 | 3.813e-05 | true | ya |
| p2 | K4 | 4 | 4 | COMBO, FLAT500, DISC10, NONE | 141000.00 | 2.123e-04 | 2.914e-04 | 2.123e-04 | 2.914e-04 | true | ya |
| p2 | K8 | 8 | 8 | NONE, COMBO, DISC10, FLAT500 | 359000.00 | 7.114e-04 | 1.145e-03 | 7.114e-04 | 1.145e-03 | true | ya |

## Detail skenario

### U01 (p1) — Aktivasi dan saldo awal

- **Masukan:** user_id=u01-p1-940352, saldo awal Enc(0)
- **Diharapkan:** 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a)
- **Aktual:** saldo mentah 4.424935763e-11 (e_abs 4.425e-11, e_rel n/a)
- **Lulus:** true
- **Langkah:**
  1. Klien membangkitkan sk, pk, rlk (p1) dan mengenkripsi 0; POST /accounts tanpa secret key -> 201
  2. GET /accounts/u01-p1-940352/balance -> ciphertext; dekripsi di klien

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo dari respons Activate | 0.00 | 0.00000000 | 4.425e-11 | n/a | true |
| saldo dari CheckBalance | 0.00 | 0.00000000 | 4.425e-11 | n/a | true |

### U01 (p2) — Aktivasi dan saldo awal

- **Masukan:** user_id=u01-p2-940352, saldo awal Enc(0)
- **Diharapkan:** 201 Created, CheckBalance didekripsi mendekati 0 (e_abs <= 0.01, e_rel n/a)
- **Aktual:** saldo mentah -1.45447917e-09 (e_abs 1.454e-09, e_rel n/a)
- **Lulus:** true
- **Langkah:**
  1. Klien membangkitkan sk, pk, rlk (p2) dan mengenkripsi 0; POST /accounts tanpa secret key -> 201
  2. GET /accounts/u01-p2-940352/balance -> ciphertext; dekripsi di klien

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo dari respons Activate | 0.00 | -0.00000000 | 1.454e-09 | n/a | true |
| saldo dari CheckBalance | 0.00 | -0.00000000 | 1.454e-09 | n/a | true |

### U02 (p1) — Persistensi kunci dan sesi

- **Masukan:** user_id=u02-p1-940352; topup 75000; beli P001 x2 COMBO; ekspor kunci ke metadata.json/secret.key/public.key/relin.key/galois-*.key
- **Diharapkan:** Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru
- **Aktual:** saldo 53000.000007, riwayat 1 entri (true), kunci sama: true
- **Lulus:** true
- **Langkah:**
  1. Aktivasi, topup 75000, transaksi P001 x2 COMBO; ekspor kunci ke berkas: keyset.json
  2. Server dihentikan (PID 1102023) dan dijalankan ulang (PID 1103004) dengan basis data SQLite yang sama
  3. Klien dijalankan ulang: kunci dimuat dari berkas (validasi pasangan kunci), tanpa keygen; public key identik: true
  4. CheckBalance dan GetTransact setelah restart; riwayat: 1 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah restart | 53000.00 | 53000.00000716 | 7.157e-06 | 1.350e-10 | true |
| total riwayat setelah restart | 22000.00 | 21999.99999285 | 7.152e-06 | 3.251e-10 | true |

### U02 (p2) — Persistensi kunci dan sesi

- **Masukan:** user_id=u02-p2-940352; topup 75000; beli P001 x2 COMBO; ekspor kunci ke metadata.json/secret.key/public.key/relin.key/galois-*.key
- **Diharapkan:** Setelah server dan klien dijalankan ulang serta kunci lama diimpor: saldo 53000 dan 1 riwayat tetap terdekripsi; tidak ada pembangkitan kunci baru
- **Aktual:** saldo 53000.000102, riwayat 1 entri (true), kunci sama: true
- **Lulus:** true
- **Langkah:**
  1. Aktivasi, topup 75000, transaksi P001 x2 COMBO; ekspor kunci ke berkas: keyset.json
  2. Server dihentikan (PID 1103004) dan dijalankan ulang (PID 1103097) dengan basis data SQLite yang sama
  3. Klien dijalankan ulang: kunci dimuat dari berkas (validasi pasangan kunci), tanpa keygen; public key identik: true
  4. CheckBalance dan GetTransact setelah restart; riwayat: 1 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah restart | 53000.00 | 53000.00010226 | 1.023e-04 | 1.929e-09 | true |
| total riwayat setelah restart | 22000.00 | 21999.99989773 | 1.023e-04 | 4.649e-09 | true |

### U03 (p1) — Isolasi antarpengguna

- **Masukan:** akun A=u03a-p1-940352 topup 12345.67; akun B=u03b-p1-940352 topup 500 lalu beli P005 x1
- **Diharapkan:** Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67
- **Aktual:** A=12345.670000, B=-4500.000009; sk B pada ciphertext A -> 2.14412e+31 (salah, tanpa pesan galat)
- **Lulus:** true
- **Langkah:**
  1. Dua akun dengan pasangan kunci berbeda; transaksi masing-masing
  2. Ciphertext saldo A didekripsi dengan sk B: hasil 2.14412e+31

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo A dengan sk A | 12345.67 | 12345.67000000 | 5.729e-10 | 4.641e-14 | true |
| saldo B dengan sk B | -4500.00 | -4500.00000940 | 9.397e-06 | 2.088e-09 | true |

> Dekripsi dengan kunci yang salah tidak menimbulkan galat dari pustaka; hasilnya angka acak (e_abs 2.144e+31 terhadap 12345.67).

### U03 (p2) — Isolasi antarpengguna

- **Masukan:** akun A=u03a-p2-940352 topup 12345.67; akun B=u03b-p2-940352 topup 500 lalu beli P005 x1
- **Diharapkan:** Saldo A dan B terpisah dan benar dengan kuncinya masing-masing; sk B pada ciphertext A tidak menghasilkan 12345.67
- **Aktual:** A=12345.670000, B=-4500.000028; sk B pada ciphertext A -> -5.78817e+43 (salah, tanpa pesan galat)
- **Lulus:** true
- **Langkah:**
  1. Dua akun dengan pasangan kunci berbeda; transaksi masing-masing
  2. Ciphertext saldo A didekripsi dengan sk B: hasil -5.78817e+43

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo A dengan sk A | 12345.67 | 12345.67000000 | 4.869e-09 | 3.944e-13 | true |
| saldo B dengan sk B | -4500.00 | -4500.00002759 | 2.759e-05 | 6.131e-09 | true |

> Dekripsi dengan kunci yang salah tidak menimbulkan galat dari pustaka; hasilnya angka acak (e_abs 5.788e+43 terhadap 12345.67).

### U04 (p1) — Topup berulang

- **Masukan:** topup berturut-turut: 100000, 2500.75, 0.5, 33333.33, 1, 12345.67
- **Diharapkan:** Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01)
- **Aktual:** saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 4.149e-09
- **Lulus:** true
- **Langkah:**
  1. 6 kali POST /accounts/u04-p1-940352/topup dengan Enc(nominal); dekripsi saldo setelah setiap langkah

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah topup #1 (+100000) | 100000.00 | 100000.00000000 | 5.384e-10 | 5.384e-15 | true |
| saldo setelah topup #2 (+2500.75) | 102500.75 | 102500.75000000 | 2.357e-09 | 2.300e-14 | true |
| saldo setelah topup #3 (+0.5) | 102501.25 | 102501.25000000 | 1.834e-09 | 1.789e-14 | true |
| saldo setelah topup #4 (+33333.33) | 135834.58 | 135834.58000000 | 3.625e-09 | 2.669e-14 | true |
| saldo setelah topup #5 (+1) | 135835.58 | 135835.58000000 | 4.149e-09 | 3.054e-14 | true |
| saldo setelah topup #6 (+12345.67) | 148181.25 | 148181.25000000 | 3.783e-09 | 2.553e-14 | true |

### U04 (p2) — Topup berulang

- **Masukan:** topup berturut-turut: 100000, 2500.75, 0.5, 33333.33, 1, 12345.67
- **Diharapkan:** Saldo hasil dekripsi pada setiap langkah = jumlah acuan (e_abs <= 0.01)
- **Aktual:** saldo akhir 148181.25000000 (acuan 148181.25), max e_abs 2.781e-09
- **Lulus:** true
- **Langkah:**
  1. 6 kali POST /accounts/u04-p2-940352/topup dengan Enc(nominal); dekripsi saldo setelah setiap langkah

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah topup #1 (+100000) | 100000.00 | 100000.00000000 | 3.201e-10 | 3.201e-15 | true |
| saldo setelah topup #2 (+2500.75) | 102500.75 | 102500.75000000 | 6.403e-10 | 6.247e-15 | true |
| saldo setelah topup #3 (+0.5) | 102501.25 | 102501.25000000 | 8.440e-10 | 8.234e-15 | true |
| saldo setelah topup #4 (+33333.33) | 135834.58 | 135834.58000000 | 7.148e-10 | 5.262e-15 | true |
| saldo setelah topup #5 (+1) | 135835.58 | 135835.58000000 | 2.781e-09 | 2.047e-14 | true |
| saldo setelah topup #6 (+12345.67) | 148181.25 | 148181.25000000 | 2.154e-09 | 1.453e-14 | true |

### U05 (p1) — Transaksi dan riwayat

- **Masukan:** topup 100000; P002 x1 NONE (tanpa diskon); P003 x2 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P001 x2 COMBO (kombinasi (acuan spesifikasi: 22000))
- **Diharapkan:** Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar
- **Aktual:** 4 transaksi tercatat, metadata cocok: true, max e_abs 6.390e-05
- **Lulus:** true
- **Langkah:**
  1. Topup lalu 4 transaksi (POST /accounts/u05-p1-940352/transactions; product_id dan discount_code terbuka, kuantitas & metadata terenkripsi)
  2. GET /accounts/u05-p1-940352/transactions: 4 entri, metadata dibulatkan ke bilangan bulat terdekat (toleransi 0.25)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan P002 x1 NONE | 15000.00 | 15000.00000219 | 2.193e-06 | 1.462e-10 | true |
| saldo setelah transaksi #1 | 85000.00 | 84999.99999781 | 2.192e-06 | 2.578e-11 | true |
| tagihan P003 x2 DISC10 | 31500.00 | 31500.00002451 | 2.451e-05 | 7.780e-10 | true |
| saldo setelah transaksi #2 | 53500.00 | 53499.99997330 | 2.670e-05 | 4.990e-10 | true |
| tagihan P004 x1 FLAT500 | 8500.00 | 8500.00003720 | 3.720e-05 | 4.377e-09 | true |
| saldo setelah transaksi #3 | 45000.00 | 44999.99993610 | 6.390e-05 | 1.420e-09 | true |
| tagihan P001 x2 COMBO | 22000.00 | 21999.99996431 | 3.569e-05 | 1.622e-09 | true |
| saldo setelah transaksi #4 | 23000.00 | 22999.99997179 | 2.821e-05 | 1.227e-09 | true |
| riwayat #1 total (P002 x1 NONE) | 15000.00 | 15000.00000219 | 2.193e-06 | 1.462e-10 | true |
| riwayat #2 total (P003 x2 DISC10) | 31500.00 | 31500.00002451 | 2.451e-05 | 7.780e-10 | true |
| riwayat #3 total (P004 x1 FLAT500) | 8500.00 | 8500.00003720 | 3.720e-05 | 4.377e-09 | true |
| riwayat #4 total (P001 x2 COMBO) | 22000.00 | 21999.99996431 | 3.569e-05 | 1.622e-09 | true |

### U05 (p2) — Transaksi dan riwayat

- **Masukan:** topup 100000; P002 x1 NONE (tanpa diskon); P003 x2 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P001 x2 COMBO (kombinasi (acuan spesifikasi: 22000))
- **Diharapkan:** Tagihan t=(p*q*(1-d))-k dan saldo sesuai acuan di setiap langkah; GetTransact memuat semua transaksi dengan metadata (produk, qty, diskon) dan total yang benar
- **Aktual:** 4 transaksi tercatat, metadata cocok: true, max e_abs 5.709e-05
- **Lulus:** true
- **Langkah:**
  1. Topup lalu 4 transaksi (POST /accounts/u05-p2-940352/transactions; product_id dan discount_code terbuka, kuantitas & metadata terenkripsi)
  2. GET /accounts/u05-p2-940352/transactions: 4 entri, metadata dibulatkan ke bilangan bulat terdekat (toleransi 0.25)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan P002 x1 NONE | 15000.00 | 14999.99999436 | 5.639e-06 | 3.759e-10 | true |
| saldo setelah transaksi #1 | 85000.00 | 85000.00000564 | 5.639e-06 | 6.634e-11 | true |
| tagihan P003 x2 DISC10 | 31500.00 | 31500.00004155 | 4.155e-05 | 1.319e-09 | true |
| saldo setelah transaksi #2 | 53500.00 | 53499.99996408 | 3.592e-05 | 6.713e-10 | true |
| tagihan P004 x1 FLAT500 | 8500.00 | 8500.00001553 | 1.553e-05 | 1.827e-09 | true |
| saldo setelah transaksi #3 | 45000.00 | 44999.99994855 | 5.145e-05 | 1.143e-09 | true |
| tagihan P001 x2 COMBO | 22000.00 | 21999.99994291 | 5.709e-05 | 2.595e-09 | true |
| saldo setelah transaksi #4 | 23000.00 | 23000.00000565 | 5.646e-06 | 2.455e-10 | true |
| riwayat #1 total (P002 x1 NONE) | 15000.00 | 14999.99999436 | 5.639e-06 | 3.759e-10 | true |
| riwayat #2 total (P003 x2 DISC10) | 31500.00 | 31500.00004155 | 4.155e-05 | 1.319e-09 | true |
| riwayat #3 total (P004 x1 FLAT500) | 8500.00 | 8500.00001553 | 1.553e-05 | 1.827e-09 | true |
| riwayat #4 total (P001 x2 COMBO) | 22000.00 | 21999.99994291 | 5.709e-05 | 2.595e-09 | true |

### U06 (p1) — Saldo tidak mencukupi

- **Masukan:** topup 10000; beli P003 x1 NONE (tagihan di atas saldo)
- **Diharapkan:** Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi
- **Aktual:** transaksi diterima, saldo -7500.000014, negatif terdeteksi: true
- **Lulus:** true
- **Langkah:**
  1. POST transaksi diterima (201) meskipun tagihan 17500 > saldo 10000
  2. Klien mendekripsi saldo: -7500.000014 -> negatif terdeteksi: true (GUI menampilkan 'Saldo tidak mencukupi')

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan | 17500.00 | 17500.00001405 | 1.405e-05 | 8.028e-10 | true |
| saldo akhir | -7500.00 | -7500.00001405 | 1.405e-05 | 1.873e-09 | true |

### U06 (p2) — Saldo tidak mencukupi

- **Masukan:** topup 10000; beli P003 x1 NONE (tagihan di atas saldo)
- **Diharapkan:** Server tetap mengurangi saldo (tanpa pemeriksaan homomorfik); klien mendeteksi saldo negatif setelah dekripsi
- **Aktual:** transaksi diterima, saldo -7500.000078, negatif terdeteksi: true
- **Lulus:** true
- **Langkah:**
  1. POST transaksi diterima (201) meskipun tagihan 17500 > saldo 10000
  2. Klien mendekripsi saldo: -7500.000078 -> negatif terdeteksi: true (GUI menampilkan 'Saldo tidak mencukupi')

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| tagihan | 17500.00 | 17500.00007777 | 7.777e-05 | 4.444e-09 | true |
| saldo akhir | -7500.00 | -7500.00007777 | 7.777e-05 | 1.037e-08 | true |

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
| perkalian #1 (level 1) | 2.25 | 2.25000000 | 3.833e-09 | 1.704e-09 | true |
| perkalian #2 (level 0) | 3.38 | 3.37500000 | 4.345e-09 | 1.287e-09 | true |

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
| perkalian #1 (level 2) | 2.25 | 2.25000000 | 1.888e-09 | 8.393e-10 | true |
| perkalian #2 (level 1) | 3.38 | 3.37500000 | 3.606e-09 | 1.069e-09 | true |
| perkalian #3 (level 0) | 5.06 | 5.06249996 | 3.877e-08 | 7.659e-09 | true |

> Tanpa bootstrapping, setiap perkalian+rescale menghabiskan satu level; profil p2 mendukung tepat 3 perkalian beruntun (tagihan butuh 2).

### U08 (p1) — Muatan dan ciphertext tidak valid

- **Masukan:** JSON rusak, tipe salah, field tak dikenal, Base64 tidak valid, biner tak dapat dimuat, ciphertext profil lain, skala salah, secret key sebagai ciphertext; lalu ciphertext yang diubah 1 byte
- **Diharapkan:** Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah
- **Aktual:** a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 3.273e+31)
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
  13. d: akun terpisah u08d-p1-940352, Enc(500) diubah 1 byte (koefisien) -> diterima server: true; saldo didekripsi 3.27305e+31 (acuan 1500)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah semua penolakan | -4000.00 | -4000.00000571 | 5.712e-06 | 1.428e-09 | true |

> Validasi format hanya memeriksa struktur, level, dan skala; perubahan isi ciphertext yang tetap valid tidak terdeteksi karena CKKS tidak menyediakan autentikasi/integritas (diperlukan MAC/tanda tangan di luar CKKS).

### U08 (p2) — Muatan dan ciphertext tidak valid

- **Masukan:** JSON rusak, tipe salah, field tak dikenal, Base64 tidak valid, biner tak dapat dimuat, ciphertext profil lain, skala salah, secret key sebagai ciphertext; lalu ciphertext yang diubah 1 byte
- **Diharapkan:** Kasus a-c: HTTP 400 dengan kode sesuai kontrak dan saldo/riwayat tidak berubah; kasus d: ciphertext termodifikasi tetap diterima (tidak terdeteksi) dan saldo menjadi salah
- **Aktual:** a-c: 11/11 kasus sesuai, data tidak berubah: true; d: diterima=true, saldo salah (e_abs 5.163e+42)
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
  13. d: akun terpisah u08d-p2-940352, Enc(500) diubah 1 byte (koefisien) -> diterima server: true; saldo didekripsi 5.16263e+42 (acuan 1500)

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo setelah semua penolakan | -4000.00 | -4000.00001807 | 1.807e-05 | 4.517e-09 | true |

> Validasi format hanya memeriksa struktur, level, dan skala; perubahan isi ciphertext yang tetap valid tidak terdeteksi karena CKKS tidak menyediakan autentikasi/integritas (diperlukan MAC/tanda tangan di luar CKKS).

### U09 (p1) — Kunci evaluasi berbeda

- **Masukan:** Evaluasi tagihan P001 x2 COMBO (acuan 22000) dengan pk akun A tetapi rlk dari pasangan kunci B
- **Diharapkan:** Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya)
- **Aktual:** terisolasi: -1.00372e+07 (e_abs 1.006e+07); via server: aktivasi diterima=true, total 9.68449e+06 (e_abs 9.662e+06)
- **Lulus:** true
- **Langkah:**
  1. Evaluasi terisolasi dengan rlk B: galat pustaka=false; hasil dekripsi sk A = -1.00372e+07 (e_abs 1.006e+07)
  2. Aktivasi server dengan pk A + rlk B: diterima=true (format valid tidak membuktikan pasangan kunci)
  3. Topup tetap benar (tanpa relinearization); transaksi P001 x2 COMBO -> total didekripsi 9.68449e+06

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| kontrol: rlk A | 22000.00 | 22000.00001452 | 1.452e-05 | 6.600e-10 | true |

> Lattigo tidak memverifikasi bahwa rlk berasal dari sk yang sama; hanya pemeriksaan di klien (validasi keyset sebelum aktivasi/impor) yang dapat mencegahnya.

### U09 (p2) — Kunci evaluasi berbeda

- **Masukan:** Evaluasi tagihan P001 x2 COMBO (acuan 22000) dengan pk akun A tetapi rlk dari pasangan kunci B
- **Diharapkan:** Pustaka tidak dapat mendeteksi rlk yang salah; hasil dekripsi dengan sk A tidak sesuai acuan (dicatat nilainya)
- **Aktual:** terisolasi: 3.43008e+19 (e_abs 3.430e+19); via server: aktivasi diterima=true, total -1.11832e+19 (e_abs 1.118e+19)
- **Lulus:** true
- **Langkah:**
  1. Evaluasi terisolasi dengan rlk B: galat pustaka=false; hasil dekripsi sk A = 3.43008e+19 (e_abs 3.430e+19)
  2. Aktivasi server dengan pk A + rlk B: diterima=true (format valid tidak membuktikan pasangan kunci)
  3. Topup tetap benar (tanpa relinearization); transaksi P001 x2 COMBO -> total didekripsi -1.11832e+19

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| kontrol: rlk A | 22000.00 | 22000.00006205 | 6.205e-05 | 2.820e-09 | true |

> Lattigo tidak memverifikasi bahwa rlk berasal dari sk yang sama; hanya pemeriksaan di klien (validasi keyset sebelum aktivasi/impor) yang dapat mencegahnya.

### U10 (p1) — Akun belum aktif

- **Masukan:** user_id=u10-p1-940352 (tidak pernah diaktifkan)
- **Diharapkan:** CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404)
- **Aktual:** 4/4 panggilan mengembalikan 404 account_not_found
- **Lulus:** true
- **Langkah:**
  1. CheckBalance -> HTTP 404 account_not_found: account "u10-p1-940352" is not activated
  2. Topup -> HTTP 404 account_not_found: account "u10-p1-940352" is not activated
  3. Transact -> HTTP 404 account_not_found: account "u10-p1-940352" is not activated
  4. GetTransact -> HTTP 404 account_not_found: account "u10-p1-940352" is not activated

### U10 (p2) — Akun belum aktif

- **Masukan:** user_id=u10-p2-940352 (tidak pernah diaktifkan)
- **Diharapkan:** CheckBalance, Topup, Transact, GetTransact -> HTTP 404 account_not_found (pilihan kontrak: 404)
- **Aktual:** 4/4 panggilan mengembalikan 404 account_not_found
- **Lulus:** true
- **Langkah:**
  1. CheckBalance -> HTTP 404 account_not_found: account "u10-p2-940352" is not activated
  2. Topup -> HTTP 404 account_not_found: account "u10-p2-940352" is not activated
  3. Transact -> HTTP 404 account_not_found: account "u10-p2-940352" is not activated
  4. GetTransact -> HTTP 404 account_not_found: account "u10-p2-940352" is not activated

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
| skalar 400000 (slot 0) pada level 0 | 400000.00 | 400000.00000000 | 1.513e-09 | 3.783e-15 | true |
| vektor penuh 400000 (4096 slot) pada level 0 | 400000.00 | 400000.00000000 | 8.731e-10 | 2.183e-15 | true |
| skalar 600000 (slot 0) pada level 0 | 600000.00 | 600000.00000000 | 6.985e-10 | 1.164e-15 | true |
| vektor penuh 600000 (4096 slot) pada level 0 | 600000.00 | -448575.99999998 | 1.049e+06 | 1.748e+00 | false |
| skalar 1e10 (slot 0) pada level 0 | 10000000000.00 | 476810794.04725498 | 9.523e+09 | 9.523e-01 | false |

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
| skalar 400000 (slot 0) pada level 0 | 400000.00 | 400000.00000000 | 1.281e-09 | 3.201e-15 | true |
| vektor penuh 400000 (8192 slot) pada level 0 | 400000.00 | 399999.99999999 | 5.821e-09 | 1.455e-14 | true |
| skalar 600000 (slot 0) pada level 0 | 600000.00 | 600000.00000000 | 3.492e-10 | 5.821e-16 | true |
| vektor penuh 600000 (8192 slot) pada level 0 | 600000.00 | -448575.99999991 | 1.049e+06 | 1.748e+00 | false |
| skalar 1e10 (slot 0) pada level 0 | 10000000000.00 | 123364421.84601451 | 9.877e+09 | 9.877e-01 | false |

> Overflow terjadi pada koefisien polinomial: |koefisien| >= q0/2 membungkus modulo q0 tanpa pesan galat. Untuk vektor penuh koefisien ke-0 = x*skala, sehingga batas 524288 berlaku umum; nilai di satu slot tersebar ke banyak koefisien (~x*skala*2/N) sehingga baru overflow jauh di atas batas. Klien memakai batas konservatif 500000 untuk saldo, nominal, dan subtotal.

### U12 (p1) — Permintaan serentak

- **Masukan:** saldo awal 20000; 10 topup 1000 dan 3 transaksi P005 x1 NONE dikirim bersamaan
- **Diharapkan:** Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang)
- **Aktual:** gagal 0, saldo 15000.000042, riwayat 3 entri
- **Lulus:** true
- **Langkah:**
  1. 13 permintaan paralel selesai, 0 gagal; server menyerialkan operasi per akun (mutex per user_id) dan menyimpan saldo+riwayat dalam satu transaksi SQL

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo akhir | 15000.00 | 15000.00004227 | 4.227e-05 | 2.818e-09 | true |

### U12 (p2) — Permintaan serentak

- **Masukan:** saldo awal 20000; 10 topup 1000 dan 3 transaksi P005 x1 NONE dikirim bersamaan
- **Diharapkan:** Semua permintaan berhasil; saldo akhir = 20000 + 10000 - 15000 = 15000; riwayat berisi 3 transaksi (tidak ada update yang hilang)
- **Aktual:** gagal 0, saldo 14999.999869, riwayat 3 entri
- **Lulus:** true
- **Langkah:**
  1. 13 permintaan paralel selesai, 0 gagal; server menyerialkan operasi per akun (mutex per user_id) dan menyimpan saldo+riwayat dalam satu transaksi SQL

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| saldo akhir | 15000.00 | 14999.99986880 | 1.312e-04 | 8.746e-09 | true |

### U13 (p1) — Transaksi batch (SIMD)

- **Masukan:** topup 200000; keranjang: P001 x2 COMBO (kombinasi); P002 x1 NONE (tanpa diskon); P003 x3 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P005 x4 NONE (tanpa diskon); lalu P001 x1 COMBO tunggal
- **Diharapkan:** Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar
- **Aktual:** 2 entri riwayat, item keranjang cocok: true, max e_abs 7.257e-05
- **Lulus:** true
- **Langkah:**
  1. POST /accounts/u13-p1-940352/transactions/batch: 5 item terbuka (product_id, discount_code), kuantitas dalam satu ciphertext vektor, metadata satu log transaksi
  2. POST /accounts/u13-p1-940352/transactions: P001 x1 COMBO setelah keranjang
  3. GET /accounts/u13-p1-940352/transactions: 2 entri; entri keranjang memuat 5 item

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| total keranjang (5 item) | 112750.00 | 112749.99992743 | 7.257e-05 | 6.436e-10 | true |
| saldo setelah keranjang | 87250.00 | 87250.00007257 | 7.257e-05 | 8.317e-10 | true |
| saldo setelah transaksi tunggal | 76500.00 | 76500.00006473 | 6.473e-05 | 8.462e-10 | true |
| riwayat: total keranjang | 112750.00 | 112749.99992743 | 7.257e-05 | 6.436e-10 | true |

### U13 (p2) — Transaksi batch (SIMD)

- **Masukan:** topup 200000; keranjang: P001 x2 COMBO (kombinasi); P002 x1 NONE (tanpa diskon); P003 x3 DISC10 (diskon persentase); P004 x1 FLAT500 (potongan tetap); P005 x4 NONE (tanpa diskon); lalu P001 x1 COMBO tunggal
- **Diharapkan:** Total keranjang = jumlah t_i=(p_i*q_i*(1-d_i))-k_i dan saldo sesuai acuan; GetTransact memuat satu entri berisi semua item; transaksi tunggal sesudahnya tetap benar
- **Aktual:** 2 entri riwayat, item keranjang cocok: true, max e_abs 1.730e-04
- **Lulus:** true
- **Langkah:**
  1. POST /accounts/u13-p2-940352/transactions/batch: 5 item terbuka (product_id, discount_code), kuantitas dalam satu ciphertext vektor, metadata satu log transaksi
  2. POST /accounts/u13-p2-940352/transactions: P001 x1 COMBO setelah keranjang
  3. GET /accounts/u13-p2-940352/transactions: 2 entri; entri keranjang memuat 5 item

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| total keranjang (5 item) | 112750.00 | 112749.99982702 | 1.730e-04 | 1.534e-09 | true |
| saldo setelah keranjang | 87250.00 | 87250.00017298 | 1.730e-04 | 1.983e-09 | true |
| saldo setelah transaksi tunggal | 76500.00 | 76500.00011804 | 1.180e-04 | 1.543e-09 | true |
| riwayat: total keranjang | 112750.00 | 112749.99982702 | 1.730e-04 | 1.534e-09 | true |

### U14 (p1) — Transaksi batch per ukuran keranjang

- **Masukan:** keranjang K2 (2 baris), K3 (3 baris), K4 (4 baris), K8 (8 baris) dari tests/data/functional.json (produk, kuantitas 1-5, dan keempat jenis diskon berbeda); tiap keranjang dibeli sekali sebagai batch dan sekali baris demi baris, masing-masing dengan akun baru
- **Diharapkan:** Untuk setiap ukuran: total keranjang dan saldo slot 0 sesuai acuan (e_abs <= 0.01), sama baiknya dengan pembelian satu per satu; riwayat batch berisi satu entri dengan semua baris berurutan
- **Aktual:** 4 keranjang, semua sesuai acuan dan riwayat cocok: true; max e_abs batch 1.658e-04
- **Lulus:** true
- **Langkah:**
  1. K2: topup 100000, lalu POST /accounts/{id}/transactions/batch dengan 2 baris (InnerSum atas 2 slot)
  2. K2: akun kedua, topup 100000, lalu 2 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 2 tagihan terdekripsi)
  3. K2: riwayat batch 1 entri (2 baris, cocok: true); riwayat satu per satu 2 entri
  4. K3: topup 150000, lalu POST /accounts/{id}/transactions/batch dengan 3 baris (InnerSum atas 4 slot)
  5. K3: akun kedua, topup 150000, lalu 3 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 3 tagihan terdekripsi)
  6. K3: riwayat batch 1 entri (3 baris, cocok: true); riwayat satu per satu 3 entri
  7. K4: topup 200000, lalu POST /accounts/{id}/transactions/batch dengan 4 baris (InnerSum atas 4 slot)
  8. K4: akun kedua, topup 200000, lalu 4 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 4 tagihan terdekripsi)
  9. K4: riwayat batch 1 entri (4 baris, cocok: true); riwayat satu per satu 4 entri
  10. K8: topup 400000, lalu POST /accounts/{id}/transactions/batch dengan 8 baris (InnerSum atas 8 slot)
  11. K8: akun kedua, topup 400000, lalu 8 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 8 tagihan terdekripsi)
  12. K8: riwayat batch 1 entri (8 baris, cocok: true); riwayat satu per satu 8 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| K2 (2 baris) batch: total keranjang | 56000.00 | 55999.99998280 | 1.720e-05 | 3.072e-10 | true |
| K2 (2 baris) batch: saldo | 44000.00 | 44000.00001720 | 1.720e-05 | 3.909e-10 | true |
| K2 (2 baris) satu per satu: total keranjang | 56000.00 | 56000.00004695 | 4.695e-05 | 8.384e-10 | true |
| K2 (2 baris) satu per satu: saldo | 44000.00 | 43999.99995305 | 4.695e-05 | 1.067e-09 | true |
| K3 (3 baris) batch: total keranjang | 81000.00 | 81000.00001894 | 1.894e-05 | 2.338e-10 | true |
| K3 (3 baris) batch: saldo | 69000.00 | 68999.99998107 | 1.893e-05 | 2.744e-10 | true |
| K3 (3 baris) satu per satu: total keranjang | 81000.00 | 81000.00006887 | 6.887e-05 | 8.502e-10 | true |
| K3 (3 baris) satu per satu: saldo | 69000.00 | 68999.99993113 | 6.887e-05 | 9.980e-10 | true |
| K4 (4 baris) batch: total keranjang | 141000.00 | 140999.99983419 | 1.658e-04 | 1.176e-09 | true |
| K4 (4 baris) batch: saldo | 59000.00 | 59000.00016581 | 1.658e-04 | 2.810e-09 | true |
| K4 (4 baris) satu per satu: total keranjang | 141000.00 | 140999.99999094 | 9.058e-06 | 6.424e-11 | true |
| K4 (4 baris) satu per satu: saldo | 59000.00 | 59000.00000906 | 9.057e-06 | 1.535e-10 | true |
| K8 (8 baris) batch: total keranjang | 359000.00 | 358999.99994431 | 5.569e-05 | 1.551e-10 | true |
| K8 (8 baris) batch: saldo | 41000.00 | 41000.00005570 | 5.570e-05 | 1.358e-09 | true |
| K8 (8 baris) satu per satu: total keranjang | 359000.00 | 359000.00021854 | 2.185e-04 | 6.087e-10 | true |
| K8 (8 baris) satu per satu: saldo | 41000.00 | 40999.99978145 | 2.185e-04 | 5.330e-09 | true |

### U14 (p2) — Transaksi batch per ukuran keranjang

- **Masukan:** keranjang K2 (2 baris), K3 (3 baris), K4 (4 baris), K8 (8 baris) dari tests/data/functional.json (produk, kuantitas 1-5, dan keempat jenis diskon berbeda); tiap keranjang dibeli sekali sebagai batch dan sekali baris demi baris, masing-masing dengan akun baru
- **Diharapkan:** Untuk setiap ukuran: total keranjang dan saldo slot 0 sesuai acuan (e_abs <= 0.01), sama baiknya dengan pembelian satu per satu; riwayat batch berisi satu entri dengan semua baris berurutan
- **Aktual:** 4 keranjang, semua sesuai acuan dan riwayat cocok: true; max e_abs batch 7.114e-04
- **Lulus:** true
- **Langkah:**
  1. K2: topup 100000, lalu POST /accounts/{id}/transactions/batch dengan 2 baris (InnerSum atas 2 slot)
  2. K2: akun kedua, topup 100000, lalu 2 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 2 tagihan terdekripsi)
  3. K2: riwayat batch 1 entri (2 baris, cocok: true); riwayat satu per satu 2 entri
  4. K3: topup 150000, lalu POST /accounts/{id}/transactions/batch dengan 3 baris (InnerSum atas 4 slot)
  5. K3: akun kedua, topup 150000, lalu 3 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 3 tagihan terdekripsi)
  6. K3: riwayat batch 1 entri (3 baris, cocok: true); riwayat satu per satu 3 entri
  7. K4: topup 200000, lalu POST /accounts/{id}/transactions/batch dengan 4 baris (InnerSum atas 4 slot)
  8. K4: akun kedua, topup 200000, lalu 4 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 4 tagihan terdekripsi)
  9. K4: riwayat batch 1 entri (4 baris, cocok: true); riwayat satu per satu 4 entri
  10. K8: topup 400000, lalu POST /accounts/{id}/transactions/batch dengan 8 baris (InnerSum atas 8 slot)
  11. K8: akun kedua, topup 400000, lalu 8 x POST /accounts/{id}/transactions dengan baris yang sama (total = jumlah 8 tagihan terdekripsi)
  12. K8: riwayat batch 1 entri (8 baris, cocok: true); riwayat satu per satu 8 entri

| Nilai | Acuan | Dekripsi mentah | e_abs | e_rel | <= toleransi |
|---|---|---|---|---|---|
| K2 (2 baris) batch: total keranjang | 56000.00 | 55999.99991140 | 8.860e-05 | 1.582e-09 | true |
| K2 (2 baris) batch: saldo | 44000.00 | 44000.00008861 | 8.861e-05 | 2.014e-09 | true |
| K2 (2 baris) satu per satu: total keranjang | 56000.00 | 55999.99995759 | 4.241e-05 | 7.573e-10 | true |
| K2 (2 baris) satu per satu: saldo | 44000.00 | 44000.00004241 | 4.241e-05 | 9.638e-10 | true |
| K3 (3 baris) batch: total keranjang | 81000.00 | 81000.00007698 | 7.698e-05 | 9.503e-10 | true |
| K3 (3 baris) batch: saldo | 69000.00 | 68999.99992302 | 7.698e-05 | 1.116e-09 | true |
| K3 (3 baris) satu per satu: total keranjang | 81000.00 | 81000.00003813 | 3.813e-05 | 4.708e-10 | true |
| K3 (3 baris) satu per satu: saldo | 69000.00 | 68999.99996187 | 3.813e-05 | 5.527e-10 | true |
| K4 (4 baris) batch: total keranjang | 141000.00 | 141000.00021230 | 2.123e-04 | 1.506e-09 | true |
| K4 (4 baris) batch: saldo | 59000.00 | 58999.99978770 | 2.123e-04 | 3.598e-09 | true |
| K4 (4 baris) satu per satu: total keranjang | 141000.00 | 141000.00029142 | 2.914e-04 | 2.067e-09 | true |
| K4 (4 baris) satu per satu: saldo | 59000.00 | 58999.99970858 | 2.914e-04 | 4.939e-09 | true |
| K8 (8 baris) batch: total keranjang | 359000.00 | 358999.99928858 | 7.114e-04 | 1.982e-09 | true |
| K8 (8 baris) batch: saldo | 41000.00 | 41000.00071142 | 7.114e-04 | 1.735e-08 | true |
| K8 (8 baris) satu per satu: total keranjang | 359000.00 | 358999.99885540 | 1.145e-03 | 3.188e-09 | true |
| K8 (8 baris) satu per satu: saldo | 41000.00 | 41000.00114461 | 1.145e-03 | 2.792e-08 | true |

## Contoh JSON

Contoh permintaan/respons (ciphertext dipotong, panjang aslinya dicatat) ada di `samples/`.
