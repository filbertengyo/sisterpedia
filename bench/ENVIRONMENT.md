# Lingkungan benchmark

Ditulis otomatis oleh `go run ./cmd/bench`. Angka di `bench/results/` hanya berlaku untuk lingkungan ini.

| Komponen | Nilai |
|---|---|
| Waktu pengukuran (UTC) | 2026-12-02T04:16:06Z |
| CPU | AMD Ryzen 7 8845HS w/ Radeon 780M Graphics |
| Core logis | 16 |
| RAM | 7.4 GiB (7931625472 byte) |
| Sistem operasi | Linux 6.6.87.2-microsoft-standard-WSL2 (linux/amd64) |
| Bahasa / runtime | Go go1.26.4, GOMAXPROCS=16 |
| Pustaka CKKS | github.com/tuneinsight/lattigo/v6 v6.2.0 (NTT bawaan) |
| Commit | d420196 (perubahan belum di-commit: true) |
| WASM node | v24.14.0 |
| WASM v8 | 13.6.233.17-node.41 |
| WASM platform | win32/x64 |

Perintah ulang: `make bench` (Linux/macOS/WSL) atau `scripts/run_bench.ps1` (Windows).
