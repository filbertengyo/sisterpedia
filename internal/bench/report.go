package bench

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

type key struct{ profile, metric, op string }

// Report builds bench/results/summary.md and bench/ENVIRONMENT.md from the
// raw CSVs in rawDir.
type Report struct {
	samples  map[key][]float64 // milliseconds
	order    map[string][]string
	sizes    map[string]map[string]SizeRow // artifact -> profile -> row
	sizeOrd  []string
	profiles []string
	batchEnv *Environment // environment of the batch comparison (may differ from the rest)
}

// BuildReport loads the raw data.
func BuildReport(rawDir string) (*Report, error) {
	samples, sizes, err := LoadRaw(rawDir)
	if err != nil {
		return nil, err
	}
	r := &Report{samples: map[key][]float64{}, order: map[string][]string{}, sizes: map[string]map[string]SizeRow{}}
	seenProfile := map[string]bool{}
	seenOp := map[string]bool{}
	for _, s := range samples {
		k := key{s.Profile, s.Metric, s.Operation}
		r.samples[k] = append(r.samples[k], float64(s.NS)/1e6)
		if !seenOp[s.Metric+"|"+s.Operation] {
			seenOp[s.Metric+"|"+s.Operation] = true
			r.order[s.Metric] = append(r.order[s.Metric], s.Operation)
		}
		if !seenProfile[s.Profile] && s.Profile != "all" {
			seenProfile[s.Profile] = true
			r.profiles = append(r.profiles, s.Profile)
		}
	}
	for _, z := range sizes {
		if r.sizes[z.Artifact] == nil {
			r.sizes[z.Artifact] = map[string]SizeRow{}
			if !isBatchSize(z.Artifact) {
				r.sizeOrd = append(r.sizeOrd, z.Artifact)
			}
		}
		r.sizes[z.Artifact][z.Profile] = z
		if !seenProfile[z.Profile] && z.Profile != "all" {
			seenProfile[z.Profile] = true
			r.profiles = append(r.profiles, z.Profile)
		}
	}
	sort.Strings(r.profiles)
	return r, nil
}

func isBatchSize(artifact string) bool {
	return strings.HasPrefix(artifact, "batch: ") || strings.HasPrefix(artifact, "single: ")
}

func (r *Report) findOp(metric, prefix string) string {
	for _, op := range r.order[metric] {
		if strings.HasPrefix(op, prefix) {
			return op
		}
	}
	return ""
}

func (r *Report) batchSize(profile, artifact string) (int, bool) {
	z, ok := r.sizes[artifact][profile]
	return z.Binary, ok
}

func (r *Report) batchSection(b *strings.Builder) {
	if len(r.order["batch_server"]) == 0 && len(r.order["batch_e2e"]) == 0 {
		return
	}
	lines := 0
	for _, p := range r.profiles {
		if n, ok := r.batchSize(p, "batch: cart lines"); ok {
			lines = n
		}
	}
	fmt.Fprintf(b, "\n## Batch (SIMD) vs satu per satu: keranjang %d baris\n\n", lines)
	fmt.Fprintf(b, "Keranjang yang sama (`K8` di `tests/data/functional.json`, juga diuji kebenarannya di U14) dibeli sebagai **satu permintaan batch** (`POST .../transactions/batch`: satu ciphertext kuantitas, InnerSum dengan rotasi) dan **satu per satu** (%d × `POST .../transactions`). ", lines)
	b.WriteString("Rasio = satu per satu ÷ batch (lebih dari 1 berarti batch lebih hemat). Waktu = median dari 30 pengukuran setelah 5 pemanasan. ")
	b.WriteString("Setiap pembelian batch yang diukur memakai **akun baru** (aktivasi dan topup tidak diukur), karena slot 1+ saldo tidak di-mask dan akan overflow bila keranjang dibeli berulang kali pada satu akun; saldo hasil dekripsi setiap run diperiksa. ")
	b.WriteString("Ukuran dihitung dari badan permintaan/respons HTTP yang sebenarnya (JSON dengan ciphertext Base64). ")
	fmt.Fprintf(b, "Hasilnya bergantung pada ukuran keranjang: waktu batch hampir tidak bertambah dengan jumlah baris, sedangkan cara satu per satu tumbuh linear, sehingga rasionya kira-kira sebanding dengan jumlah baris (di sini %d).\n\n", lines)

	b.WriteString("| Besaran |")
	for _, p := range r.profiles {
		fmt.Fprintf(b, " %s batch | %s satu per satu | %s rasio |", p, p, p)
	}
	b.WriteString("\n|---|")
	for range r.profiles {
		b.WriteString("---|---|---|")
	}
	b.WriteString("\n")

	timeRow := func(label, metric, batchOp, singlePrefix string) {
		fmt.Fprintf(b, "| %s |", label)
		for _, p := range r.profiles {
			x, okX := r.stat(p, metric, batchOp)
			y, okY := r.stat(p, metric, r.findOp(metric, singlePrefix))
			if okX && okY && x.Median > 0 {
				fmt.Fprintf(b, " %s | %s | %.2fx |", ms(x.Median), ms(y.Median), y.Median/x.Median)
			} else {
				b.WriteString(" - | - | - |")
			}
		}
		b.WriteString("\n")
	}
	timeRowOp := func(label, metric, batchOp, singlePrefix, suffix string) {
		single := ""
		for _, op := range r.order[metric] {
			if strings.HasPrefix(op, singlePrefix) && strings.HasSuffix(op, suffix) {
				single = op
			}
		}
		fmt.Fprintf(b, "| %s |", label)
		for _, p := range r.profiles {
			x, okX := r.stat(p, metric, batchOp)
			y, okY := r.stat(p, metric, single)
			if okX && okY && x.Median > 0 {
				fmt.Fprintf(b, " %s | %s | %.2fx |", ms(x.Median), ms(y.Median), y.Median/x.Median)
			} else {
				b.WriteString(" - | - | - |")
			}
		}
		b.WriteString("\n")
	}
	timeRow("evaluasi server, tanpa jaringan/DB (ms)", "batch_server", "batch.total", "single.total")
	timeRow("end-to-end per keranjang (ms)", "batch_e2e", "batch", "single (")
	timeRowOp("enkripsi klien per keranjang (ms)", "batch_e2e", "batch.client_encrypt", "single (", ".client_encrypt")
	timeRowOp("dekripsi klien per keranjang (ms)", "batch_e2e", "batch.client_decrypt", "single (", ".client_decrypt")
	sizeRow := func(label string, f func(p, mode string) (float64, bool), format func(float64) string) {
		fmt.Fprintf(b, "| %s |", label)
		for _, p := range r.profiles {
			x, okX := f(p, "batch")
			y, okY := f(p, "single")
			if okX && okY && x > 0 {
				fmt.Fprintf(b, " %s | %s | %.2fx |", format(x), format(y), y/x)
			} else {
				b.WriteString(" - | - | - |")
			}
		}
		b.WriteString("\n")
	}
	get := func(name string) func(p, mode string) (float64, bool) {
		return func(p, mode string) (float64, bool) {
			v, ok := r.batchSize(p, mode+": "+name)
			return float64(v), ok
		}
	}
	both := func(p, mode string) (float64, bool) {
		a, okA := r.batchSize(p, mode+": request bytes")
		c, okC := r.batchSize(p, mode+": response bytes")
		return float64(a + c), okA && okC
	}
	count := func(v float64) string { return fmt.Sprintf("%.0f", v) }
	kibF := func(v float64) string { return kib(int(v)) }
	sizeRow("permintaan HTTP per keranjang", get("requests"), count)
	sizeRow("data dikirim per keranjang (KiB)", get("request bytes"), kibF)
	sizeRow("data diterima per keranjang (KiB)", get("response bytes"), kibF)
	sizeRow("total data per keranjang (KiB)", both, kibF)
	sizeRow("riwayat tersimpan: respons GetTransact (KiB)", get("history bytes"), kibF)

	if r.batchEnv != nil {
		fmt.Fprintf(b, "\nDiukur pada %s (UTC) di %s, %d core logis, %s, %s.\n", r.batchEnv.Timestamp, r.batchEnv.CPU, r.batchEnv.Cores, r.batchEnv.OSVersion, r.batchEnv.GoVersion)
	}

	b.WriteString("\n**Biaya sekali per akun.** Batch membutuhkan Galois key, yang dikirim sekali saat Activate. Titik impas = berapa keranjang sampai penghematan data per keranjang menutup biaya itu:\n\n")
	b.WriteString("| Profil | `galois_keys` di Activate (KiB) | hemat per keranjang (KiB) | impas setelah |\n|---|---|---|---|\n")
	for _, p := range r.profiles {
		g, okG := r.batchSize(p, "batch: galois_keys bytes (Activate, once)")
		x, okX := both(p, "batch")
		y, okY := both(p, "single")
		if !okG || !okX || !okY || y <= x {
			continue
		}
		saved := y - x
		fmt.Fprintf(b, "| %s | %s | %s | %.0f keranjang |\n", p, kib(g), kib(int(saved)), math.Ceil(float64(g)/saved))
	}

	r.table(b, "batch_server", "Rincian evaluasi server batch (tanpa jaringan dan basis data)", "Langkah yang sama dengan `transact.TransactBatch`, diukur satu per satu; `batch.total` = satu panggilan `TransactBatch`, `single.total` = baris yang sama lewat `Transact` berturut-turut (saldo diteruskan). `inner_sum` = log2(lebar) rotasi + penjumlahan.")
	r.table(b, "batch_e2e", "Rincian end-to-end batch vs satu per satu", "Klien Go native terhadap biner server nyata melalui HTTP lokal; termasuk enkripsi klien, HTTP, evaluasi + SQLite, dan dekripsi. Baris `single` = seluruh baris keranjang berturut-turut (waktu enkripsi/dekripsi klien dijumlahkan).")
}

func (r *Report) stat(profile, metric, op string) (Summary, bool) {
	xs := r.samples[key{profile, metric, op}]
	s, err := Summarize(xs)
	return s, err == nil
}

func ms(v float64) string {
	switch {
	case v >= 100:
		return fmt.Sprintf("%.1f", v)
	case v >= 1:
		return fmt.Sprintf("%.3f", v)
	default:
		return fmt.Sprintf("%.4f", v)
	}
}

func kib(n int) string { return fmt.Sprintf("%.1f", float64(n)/1024) }

func (r *Report) table(b *strings.Builder, metric, title, note string) {
	ops := r.order[metric]
	if len(ops) == 0 {
		return
	}
	fmt.Fprintf(b, "\n### %s\n\n", title)
	if note != "" {
		fmt.Fprintf(b, "%s\n\n", note)
	}
	b.WriteString("| Operasi |")
	for _, p := range r.profiles {
		fmt.Fprintf(b, " %s median (ms) | %s P95 (ms) | n |", p, p)
	}
	b.WriteString("\n|---|")
	for range r.profiles {
		b.WriteString("---|---|---|")
	}
	b.WriteString("\n")
	for _, op := range ops {
		fmt.Fprintf(b, "| %s |", op)
		for _, p := range r.profiles {
			if s, ok := r.stat(p, metric, op); ok {
				fmt.Fprintf(b, " %s | %s | %d |", ms(s.Median), ms(s.P95), s.N)
			} else {
				b.WriteString(" - | - | - |")
			}
		}
		b.WriteString("\n")
	}
}

// WASM vs native pairs: (native metric, native op, wasm metric, wasm op, label).
var wasmPairs = [][5]string{
	{"keygen", "total", "keygen_wasm", "genKeys", "pembangkitan kunci (params+sk+pk+rlk)"},
	{"client", "encode+encrypt amount", "client_wasm", "encryptScalar amount", "encode+enkripsi nominal"},
	{"client", "encode+encrypt metadata", "client_wasm", "encryptVector metadata", "encode+enkripsi metadata (3 slot)"},
	{"client", "decrypt+decode balance", "client_wasm", "decryptScalar balance", "dekripsi+decode saldo"},
	{"client", "decrypt+decode metadata", "client_wasm", "decryptVector metadata", "dekripsi+decode metadata"},
}

// Markdown renders summary.md.
func (r *Report) Markdown(env *Environment, wasmEnv map[string]any) string {
	var b strings.Builder
	b.WriteString("# Ringkasan benchmark (Tabel 2.7)\n\n")
	fmt.Fprintf(&b, "Dibuat otomatis oleh `go run ./cmd/bench -report` pada %s dari data mentah di `bench/results/raw/`.\n\n", time.Now().UTC().Format(time.RFC3339))
	b.WriteString("**Prosedur.** Untuk setiap profil: 5 pengulangan pemanasan (tidak dicatat) lalu 30 pengukuran dengan masukan dan rangkaian operasi yang sama. ")
	b.WriteString("Waktu diukur dengan jam monotonik (`time.Now`/`time.Since` di Go, `performance.now()` di Node). ")
	b.WriteString("Median = nilai tengah (rata-rata dua nilai tengah bila n genap). ")
	b.WriteString("**P95 nearest-rank** = elemen ke-⌈0,95·n⌉ dari data terurut dengan posisi mulai 1 (n = 30 → elemen ke-29).\n\n")
	if env != nil {
		fmt.Fprintf(&b, "Lingkungan: %s, %d core logis, RAM %.1f GiB, %s %s, %s, %s (detail: `bench/ENVIRONMENT.md`).\n",
			env.CPU, env.Cores, float64(env.RAMBytes)/(1<<30), env.OSVersion, env.Arch, env.GoVersion, env.Lattigo)
	}

	b.WriteString("\n## Waktu\n")
	r.table(&b, "keygen", "Pembangkitan kunci (klien, native Go)", "Dipisahkan dari operasi layanan. `params` = pembentukan parameter (`NewParametersFromLiteral`, termasuk tabel NTT); `total` = jumlah keempat tahap pada run yang sama.")
	r.table(&b, "client", "Kriptografi klien (native Go, tanpa jaringan)", "`encode` dan `encrypt` diukur terpisah pada run yang sama; `encode+encrypt` = keduanya. Dekripsi `balance`/`total` pada level L-2 (hasil transaksi), `metadata` pada level L.")
	r.table(&b, "server", "Evaluasi server (tanpa jaringan dan basis data)", "Operasi yang sama dengan server (`internal/server/transact`). `mul_*` = perkalian ciphertext×ciphertext **termasuk relinearization dan rescale** (satu panggilan evaluator, tidak dapat dipisah), `sub_*` = pengurangan **termasuk penyelarasan level/skala**, `encrypt_*` = enkripsi konstanta katalog dengan pk pengguna. `topup.total` = penjumlahan saldo + nominal (termasuk penyelarasan), `transact.total` = seluruh evaluasi tagihan dan pengurangan saldo.")
	r.table(&b, "e2e", "End-to-end (enkripsi klien → HTTP → evaluasi + SQLite → dekripsi)", "Klien Go native terhadap biner server nyata (proses terpisah, SQLite) melalui HTTP lokal.")
	r.table(&b, "keygen_wasm", "Pembangkitan kunci (WebAssembly, Node)", "Fungsi jembatan `genKeys` menggabungkan params+sk+pk+rlk dan serialisasi Base64 dalam satu panggilan; diukur gabungan.")
	r.table(&b, "client_wasm", "Kriptografi klien (WebAssembly, Node)", "Fungsi jembatan menggabungkan decode Base64 kunci (di-cache), encode, enkripsi, dan serialisasi Base64 dalam satu panggilan.")

	if len(r.order["keygen_wasm"]) > 0 || len(r.order["client_wasm"]) > 0 {
		b.WriteString("\n### WASM vs native (median)\n\n| Operasi |")
		for _, p := range r.profiles {
			fmt.Fprintf(&b, " %s native (ms) | %s WASM (ms) | rasio |", p, p)
		}
		b.WriteString("\n|---|")
		for range r.profiles {
			b.WriteString("---|---|---|")
		}
		b.WriteString("\n")
		for _, pr := range wasmPairs {
			fmt.Fprintf(&b, "| %s |", pr[4])
			for _, p := range r.profiles {
				n, okN := r.stat(p, pr[0], pr[1])
				w, okW := r.stat(p, pr[2], pr[3])
				switch {
				case okN && okW:
					fmt.Fprintf(&b, " %s | %s | %.2fx |", ms(n.Median), ms(w.Median), w.Median/n.Median)
				case okN:
					fmt.Fprintf(&b, " %s | - | - |", ms(n.Median))
				default:
					b.WriteString(" - | - | - |")
				}
			}
			b.WriteString("\n")
		}
	}

	if len(r.sizeOrd) > 0 {
		b.WriteString("\n## Ukuran artefak (data hasil serialisasi)\n\nUkuran biner = keluaran `MarshalBinary`/`MarshalJSON` Lattigo; Base64 = panjang string di JSON. 1 KiB = 1024 byte.\n\n| Artefak |")
		for _, p := range r.profiles {
			fmt.Fprintf(&b, " %s biner (byte) | %s biner (KiB) | %s Base64 (byte) | %s Base64 (KiB) |", p, p, p, p)
		}
		b.WriteString("\n|---|")
		for range r.profiles {
			b.WriteString("---|---|---|---|")
		}
		b.WriteString("\n")
		for _, a := range r.sizeOrd {
			fmt.Fprintf(&b, "| %s |", a)
			for _, p := range r.profiles {
				z, ok := r.sizes[a][p]
				if !ok {
					z, ok = r.sizes[a]["all"]
				}
				if ok {
					fmt.Fprintf(&b, " %d | %s | %d | %s |", z.Binary, kib(z.Binary), z.Base64, kib(z.Base64))
				} else {
					b.WriteString(" - | - | - | - |")
				}
			}
			b.WriteString("\n")
		}
	}

	r.batchSection(&b)

	if len(r.profiles) >= 2 {
		p1, p2 := r.profiles[0], r.profiles[1]
		b.WriteString("\n## Perbandingan otomatis " + p2 + " terhadap " + p1 + " (rasio median)\n\n| Besaran | Rasio |\n|---|---|\n")
		for _, x := range [][3]string{
			{"keygen", "total", "pembangkitan kunci total"}, {"keygen", "rlk", "relinearization key"},
			{"client", "encode+encrypt amount", "encode+enkripsi"}, {"client", "decrypt+decode balance", "dekripsi saldo"},
			{"server", "mul_1", "Mult + relin + rescale (1)"}, {"server", "mul_2", "Mult + relin + rescale (2)"},
			{"server", "transact.total", "evaluasi Transact"}, {"e2e", "transact", "end-to-end Transact"},
		} {
			a, okA := r.stat(p1, x[0], x[1])
			c, okC := r.stat(p2, x[0], x[1])
			if okA && okC && a.Median > 0 {
				fmt.Fprintf(&b, "| %s | %.2fx |\n", x[2], c.Median/a.Median)
			}
		}
		for _, x := range [][2]string{{"public_key", "public key"}, {"relin_key", "relinearization key"}, {"ct_balance_fresh", "ciphertext saldo (level L)"}} {
			a, okA := r.sizes[x[0]][p1]
			c, okC := r.sizes[x[0]][p2]
			if okA && okC && a.Binary > 0 {
				fmt.Fprintf(&b, "| ukuran %s | %.2fx |\n", x[1], float64(c.Binary)/float64(a.Binary))
			}
		}
	}
	if wasmEnv != nil {
		js, _ := json.Marshal(wasmEnv)
		fmt.Fprintf(&b, "\nLingkungan WASM: `%s`\n", js)
	}
	return b.String()
}

// EnvironmentMarkdown renders bench/ENVIRONMENT.md.
func EnvironmentMarkdown(env *Environment, wasmEnv map[string]any) string {
	var b strings.Builder
	b.WriteString("# Lingkungan benchmark\n\nDitulis otomatis oleh `go run ./cmd/bench`. Angka di `bench/results/` hanya berlaku untuk lingkungan ini.\n\n| Komponen | Nilai |\n|---|---|\n")
	if env != nil {
		rows := [][2]string{
			{"Waktu pengukuran (UTC)", env.Timestamp}, {"CPU", env.CPU}, {"Core logis", fmt.Sprint(env.Cores)},
			{"RAM", fmt.Sprintf("%.1f GiB (%d byte)", float64(env.RAMBytes)/(1<<30), env.RAMBytes)},
			{"Sistem operasi", env.OSVersion + " (" + env.OS + "/" + env.Arch + ")"}, {"Bahasa / runtime", "Go " + env.GoVersion + ", GOMAXPROCS=" + fmt.Sprint(env.GOMAXPROCS)},
			{"Pustaka CKKS", env.Lattigo + " (NTT bawaan)"}, {"Commit", fmt.Sprintf("%s (perubahan belum di-commit: %v)", env.GitCommit, env.GitDirty)},
		}
		for _, r := range rows {
			fmt.Fprintf(&b, "| %s | %s |\n", r[0], r[1])
		}
	}
	for _, k := range []string{"node", "v8", "platform", "go_wasm"} {
		if v, ok := wasmEnv[k]; ok {
			fmt.Fprintf(&b, "| WASM %s | %v |\n", k, v)
		}
	}
	b.WriteString("\nPerintah ulang: `make bench` (Linux/macOS/WSL) atau `scripts/run_bench.ps1` (Windows).\n")
	return b.String()
}

// ReadEnv loads a JSON environment file (nil if missing).
func ReadEnv(path string) (*Environment, map[string]any) {
	var e Environment
	b, err := os.ReadFile(path) // #nosec G304 -- benchmark output directory
	if err != nil {
		return nil, nil
	}
	if json.Unmarshal(b, &e) != nil {
		return nil, nil
	}
	return &e, nil
}

// ReadAny loads a JSON object file (nil if missing).
func ReadAny(path string) map[string]any {
	b, err := os.ReadFile(path) // #nosec G304 -- benchmark output directory
	if err != nil {
		return nil
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return nil
	}
	return m
}

// WriteReport writes summary.md (in resultsDir) and ENVIRONMENT.md (in benchDir).
func WriteReport(resultsDir, benchDir string) error {
	r, err := BuildReport(filepath.Join(resultsDir, "raw"))
	if err != nil {
		return err
	}
	env, _ := ReadEnv(filepath.Join(resultsDir, "raw", "environment_native.json"))
	r.batchEnv, _ = ReadEnv(filepath.Join(resultsDir, "raw", "environment_batch.json"))
	wasmEnv := ReadAny(filepath.Join(resultsDir, "raw", "environment_wasm.json"))
	if err := os.WriteFile(filepath.Join(resultsDir, "summary.md"), []byte(r.Markdown(env, wasmEnv)), 0o600); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(benchDir, "ENVIRONMENT.md"), []byte(EnvironmentMarkdown(env, wasmEnv)), 0o600)
}
