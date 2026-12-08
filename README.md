# NKA Shop: toko daring dengan saldo terenkripsi CKKS

Tugas 4 IF4020 Kriptografi, kelompok 19.

| Nama | NIM |
| --- | --- |
| Zulfaqqar Nayaka | 13523094 |
| Dita Maheswari | 13523125 |
| Naufarrel Zhafif | 13523149 |

NKA Shop adalah simulasi toko daring yang menyimpan saldo, nominal topup, kuantitas, dan tagihan sebagai *ciphertext* skema CKKS. Server menghitung tagihan `t = p × q × (1 − d) − k` dan memperbarui saldo langsung pada *ciphertext*, tanpa pernah memegang kunci rahasia. Kunci rahasia hanya ada di perangkat pengguna, di layanan lokal klien yang juga menyajikan GUI.

```
GUI (browser) ──/api──▶ layanan lokal klien ──REST, ciphertext──▶ server toko
                         memegang kunci rahasia                    hanya pk, rlk, ciphertext
                         enkripsi dan dekripsi                     Add, Sub, Mult, relin, rescale
```

Dokumentasi API: <https://nayakazna.github.io/IF4020-19-Tubes4/>

Video demo: <https://www.youtube.com/watch?v=i0CGK0UNkpw>

Laporan lengkap: [`13523094_13523125_13523149_Tugas4_IF4020.pdf`](13523094_13523125_13523149_Tugas4_IF4020.pdf).

## Tech stack

| Bagian | Teknologi |
| --- | --- |
| Server toko (`cmd/server`) | Go 1.27, `net/http` pustaka standar, penyimpanan berkas JSON atomik |
| Layanan lokal klien (`cmd/client`) | Go 1.27, menyajikan GUI dan `/api` |
| Kriptografi (`internal/he`) | [Lattigo](https://github.com/tuneinsight/lattigo) v6.2.0, skema CKKS |
| GUI (`web/`) | Svelte 5, TypeScript, Vite |
| Pengujian | `go test` (unit dan *end-to-end*), program benchmark `tests/bench` |
| Dokumentasi API | swag (OpenAPI) dan doc2go, lewat `scripts/docs.sh`; di-*host* di GitHub Pages oleh GitHub Actions |

## Dependensi

- Go 1.27 atau lebih baru. Dependensi Go tercatat di [`go.mod`](go.mod) dan terunduh otomatis; satu-satunya dependensi langsung adalah `github.com/tuneinsight/lattigo/v6 v6.2.0`.
- Node.js 24 dan npm, hanya untuk membangun GUI. Versi paket ada di [`web/package.json`](web/package.json).
- Opsional: Docker dengan Compose, untuk menjalankan semuanya tanpa memasang Go dan Node.

Tidak ada basis data terpisah. Server menyimpan tiap akun di `var/server/<id>.json` beserta `<id>.pk` dan `<id>.rlk`; berkas ditulis ke berkas sementara lalu di-*rename* supaya atomik. Direktori dibuat otomatis saat server pertama kali jalan.

### Parameter CKKS

Dua profil di [`configs/profiles.json`](configs/profiles.json). Keduanya bisa menjalankan seluruh alur.

| Profil | LogN | Slot | LogQ | LogP | Skala Δ | Level maksimum |
| --- | --- | --- | --- | --- | --- | --- |
| `kecil` (bawaan) | 13 | 4096 | 50, 40, 40, 40 | 45 | 2^40 | 3 |
| `besar` | 14 | 8192 | 60, 45, 45, 45 | 60 | 2^45 | 3 |

Tagihan memakai dua perkalian *ciphertext* × *ciphertext*, jadi saldo turun dari level 3 ke level 1 pada transaksi pertama dan tetap di level itu setelahnya. Perkalian ketiga masih mungkin, perkalian keempat ditolak pustaka (lihat U07).

Data katalog dan aturan diskon ada di [`data/catalog.json`](data/catalog.json): tiga produk dan empat diskon (tanpa diskon, 10%, potongan Rp500, dan kombinasi 10% + Rp500).

## Menjalankan

Dari akar repositori, di dua terminal:

```bash
go run ./cmd/server
```

```bash
cd web && npm install && VITE_MOCK=false npm run build && cd ..
go run ./cmd/client
```

Buka http://localhost:8081. Akun baru memakai profil `kecil`; jalankan klien dengan `-profile besar` untuk profil besar.

| Program | Flag penting | Bawaan |
| --- | --- | --- |
| `cmd/server` | `-addr`, `-data`, `-catalog` | `localhost:8080`, `var/server`, `data/catalog.json` |
| `cmd/client` | `-addr`, `-server`, `-keys`, `-profile`, `-web` | `localhost:8081`, `http://localhost:8080`, `var/client`, `kecil`, `web/dist` |

Dengan Docker:

```bash
docker compose up -d --build                  # GUI di http://localhost:8081
NKASHOP_PROFILE=besar docker compose up -d    # klien memakai profil besar
docker compose down                           # data tetap; tambahkan -v untuk menghapus
```

Kedua port hanya terbuka di mesin sendiri. Server tidak punya autentikasi dan klien menyimpan kunci rahasia, jadi jangan meng-*host* klien untuk orang lain.

## Cara memakai GUI

1. **Aktifkan akun.** Isi ID pengguna di kolom Akun (huruf kecil, angka, `-` atau `_`, paling banyak 32 karakter), lalu tekan **Aktifkan akun**. Layanan lokal membangkitkan kunci, mengenkripsi saldo nol, dan memanggil `Activate`. Akun yang sudah ada dipilih lewat **Pilih akun**.
2. **Isi saldo.** Di panel Saldo, pilih nominal cepat atau ketik di **Nominal lain**, lalu tekan **Isi saldo** (`Topup`). **Periksa saldo** memanggil `CheckBalance`.
3. **Belanja.** Pilih produk di **Katalog**, atur **Jumlah** dengan tombol − dan +, pilih **Diskon**, lalu periksa **Perkiraan total**. GUI memperingatkan **Saldo kurang** sebelum membayar. Tekan **Bayar** (`Transact`); struk tagihan muncul setelahnya.
4. **Riwayat.** Panel **Riwayat transaksi** (`GetTransact`) menampilkan transaksi terbaru lebih dulu, dengan metadata yang didekripsi di perangkat.
5. **Plainteks dan Cipherteks.** Pengalih **Tampilan** menunjukkan hasil dekripsi mentah sebelum dibulatkan, berdampingan dengan pratinjau Base64 *ciphertext*. **Lalu lintas ke server** menampilkan permintaan dan respons yang benar-benar dikirim.
6. **Kunci.** **Ekspor kunci** mengunduh berkas kunci akun; **Impor kunci** memasangnya kembali di perangkat lain atau setelah instalasi ulang. Bila kunci rahasia tidak ada di perangkat, GUI menandai akun dengan **Kunci hilang** dan saldo tidak bisa dibaca.

Berkas ekspor adalah satu JSON berisi `user_id`, parameter, kunci rahasia, kunci publik, dan *relinearization key*, masing-masing Base64 dari serialisasi biner Lattigo. Berkas ini memuat kunci rahasia: simpan seperti kata sandi.

GUI juga bisa dijalankan tanpa server dengan layanan tiruan: `cd web && npm install && npm run dev`.

## Kontrak REST API

Server menerima dan mengirim JSON. Semua bidang biner (parameter, kunci, *ciphertext*) berupa string Base64 standar dari serialisasi biner Lattigo. Uang dienkripsi dalam rupiah di slot 0.

| Metode dan jalur | Layanan | Masukan | Keluaran |
| --- | --- | --- | --- |
| `GET /catalog` | Katalog | | `{ products, discounts }` |
| `POST /activate` | Activate | `{ user_id, params, public_key, relin_key, initial_balance }` | `{ user_id, balance }` |
| `GET /balance/{id}` | CheckBalance | | `{ user_id, balance }` |
| `POST /topup` | Topup | `{ user_id, amount }` | `{ user_id, balance }` |
| `POST /transact` | Transact | `{ user_id, product_id, discount_id, quantity, metadata }` | `{ transaction_id, total, balance }` |
| `GET /transactions/{id}` | GetTransact | | `[{ transaction_id, product_id, discount_id, quantity, metadata, total }]`, terbaru lebih dulu |
| `POST /transact/batch` | Bonus SIMD | `{ user_id, items: [{ product_id, discount_id }], quantities }` | `{ user_id, count, totals }` |

`metadata` mengenkripsi vektor `[ID produk, kuantitas, ID diskon]` di slot 0 sampai 2. Pada batch, slot ke-i `quantities` dan `totals` milik `items[i]`; jumlah item 1 sampai jumlah slot.

| Status | Arti |
| --- | --- |
| 200 | Berhasil |
| 400 | JSON, tipe, Base64, parameter, kunci, atau *ciphertext* tidak valid; produk atau diskon tidak ada |
| 404 | Akun belum diaktifkan |
| 409 | ID sudah aktif |
| 500 | Galat server |

Setiap galat berbentuk `{ "message": "..." }`, dan permintaan yang ditolak tidak mengubah saldo maupun riwayat. Server tidak bisa membandingkan angka terenkripsi, jadi `Transact` tidak memeriksa kecukupan saldo: saldo boleh menjadi negatif dan klien yang mendeteksinya setelah dekripsi.

Contoh:

```bash
curl http://localhost:8080/catalog
curl -X POST http://localhost:8080/topup -H 'Content-Type: application/json' \
     -d '{"user_id":"alice","amount":"<base64 ciphertext>"}'
```

### Dokumentasi API

Dokumentasi lengkap, dengan tipe dan arti setiap bidang masukan dan keluaran, kode status, dan contoh, ada di <https://nayakazna.github.io/IF4020-19-Tubes4/>. Isinya:

- `index.html`: Swagger UI untuk HTTP API server, dari spesifikasi OpenAPI (Swagger 2.0) yang dibentuk [swag](https://github.com/swaggo/swag) dari anotasi `// @Summary`, `// @Param`, dan seterusnya di `cmd/server`. Deskripsi bidang diambil dari komentar struct di `internal/proto` dan `internal/catalog`, sedangkan contohnya dari tag `example`.
- `openapi.json`: spesifikasi yang sama, untuk diimpor ke Postman atau pembangkit klien.
- `go/`: dokumentasi paket Go (`internal/he`, `internal/proto`, dan lainnya) dari komentar kode, dibentuk [doc2go](https://github.com/abhinav/doc2go).

Untuk membangunnya secara lokal (butuh Go dan akses internet saat pertama kali):

```bash
bash scripts/docs.sh        # hasil di var/docs/, buka var/docs/index.html
```

Workflow [`.github/workflows/docs.yml`](.github/workflows/docs.yml) menjalankan skrip yang sama di setiap *push* ke `main` yang mengubah kode, lalu menerbitkan `var/docs/` ke GitHub Pages. Kontrak antara GUI dan layanan lokal klien ada di [`docs/kontrak-gui.md`](docs/kontrak-gui.md).

## Pengujian

### Skenario U01 sampai U10

| ID | Skenario | Tes |
| --- | --- | --- |
| U01 | Aktivasi dan saldo awal | `tests/e2e`: `TestU01ActivateAndInitialBalance` |
| U02 | Persistensi kunci dan sesi | `tests/e2e`: `TestU02KeyAndSessionPersistence` |
| U03 | Isolasi antarpengguna | `tests/e2e`: `TestU03UserIsolation` |
| U04 | Topup berulang | `tests/e2e`: `TestU04RepeatedTopup` |
| U05 | Transaksi dan riwayat | `tests/e2e`: `TestU05TransactAndHistory` |
| U06 | Saldo tidak mencukupi | `tests/e2e`: `TestU06InsufficientBalance` |
| U07 | Batas kedalaman perkalian | `internal/he`: `TestDepthChainRunsOutOfLevels` |
| U08 | Muatan dan *ciphertext* tidak valid | `tests/e2e`: `TestU08InvalidPayload`, `TestU08TamperedCiphertext` |
| U09 | Kunci evaluasi berbeda | `internal/he`: `TestWrongRelinKeyGivesWrongBill` |
| U10 | Akun belum aktif | `tests/e2e`: `TestU10InactiveAccount` |

Tes *end-to-end* membangun dan menjalankan server serta klien sendiri dengan direktori data sementara. Toleransi galat absolut uang adalah Rp0,01; hasil dekripsi dicatat sebelum dibulatkan.

```bash
go test ./...                                         # semua tes, profil kecil
go test ./tests/... -v                                # e2e dengan log hasil dekripsi dan galat
NKASHOP_PROFILE=besar go test ./tests/... -v          # e2e dengan profil besar
go test ./internal/he -v -run 'Depth|WrongRelin'      # U07 dan U09, kedua profil
NKASHOP_SERVER=http://localhost:8080 go test ./tests/...   # e2e terhadap server yang sudah jalan
```

### Benchmark dan galat

```bash
go run ./tests/bench                   # kedua profil, hasil di bench-results/
go run ./tests/bench -profile kecil    # satu profil
```

Program ini menjalankan server sendiri, lalu untuk setiap profil mengukur pembangkitan kunci, kriptografi klien, evaluasi server (Add, Sub, Mult, relinearization, rescaling, dan SIMD), serta waktu *end-to-end* Topup dan Transact lewat HTTP. Setiap metrik: 5 putaran pemanasan, 30 putaran diukur dengan jam monotonik, dilaporkan sebagai median dan P95 *nearest-rank* (posisi ⌈0,95 n⌉). Program yang sama mencatat ukuran artefak (biner dan Base64) dan menjalankan lima rangkaian transaksi per profil, membandingkan setiap perubahan saldo dengan acuan bilangan rasional.

Hasil yang dipakai di laporan ada di [`bench-results/`](bench-results/):

| Berkas | Isi |
| --- | --- |
| `summary.csv`, `summary.md` | Median, P95, min, max per metrik dan profil |
| `timings.csv` | Data mentah 30 pengukuran per metrik, dalam nanodetik |
| `sizes.csv` | Ukuran parameter, kunci, dan *ciphertext* |
| `sequences.csv` | Lima rangkaian per profil: hasil dekripsi, acuan, galat absolut dan relatif |
| `environment.txt` | Perangkat keras, OS, versi Go dan Lattigo |
| `tests-kecil.log`, `tests-besar.log` | Keluaran `go test -v` untuk kedua profil |

## Struktur repositori

```
cmd/server/        server toko: lima layanan dan batch SIMD
cmd/client/        layanan lokal klien: kunci, enkripsi, dekripsi, GUI
internal/he/       pembungkus Lattigo: kunci, tagihan, validasi masukan tak tepercaya
internal/proto/    struct JSON antara klien dan server
internal/catalog/  pembaca katalog
web/               GUI Svelte
configs/           profil parameter CKKS
data/              katalog dan aturan diskon
tests/e2e/         skenario U01 sampai U10 lewat HTTP
tests/bench/       benchmark dan rangkaian transaksi
bench-results/     data mentah pengukuran
docs/              kontrak GUI, pembagian tugas, sumber laporan LaTeX
scripts/docs.sh    pembangkit dokumentasi API
```

Repositori tidak memuat kunci apa pun. Kunci untuk pengujian dibangkitkan saat tes berjalan dan dihapus bersama direktori sementaranya.
