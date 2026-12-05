# Kontrak GUI dan layanan lokal klien

GUI hanya memanggil layanan lokal klien (Go, `cmd/client`) di origin yang sama, di bawah `/api`. Layanan lokal memegang kunci rahasia, mengenkripsi masukan, mendekripsi keluaran, lalu meneruskan ciphertext ke server. Tipe TypeScript ada di `web/src/lib/types.ts` dan harus sama persis dengan struct Go di `cmd/client/main.go`.

Setiap respons berbentuk `{ "data": T, "wire": Wire }`. `wire` adalah isi permintaan dan respons yang benar-benar dikirim ke server, dengan ciphertext Base64 utuh. GUI memotongnya untuk tampilan Cipherteks. `wire` bernilai `null` bila layanan lokal menjawab tanpa menghubungi server (daftar akun, impor kunci).

`Sealed<T>` adalah nilai hasil dekripsi beserta ciphertext-nya:

| Bidang | Tipe | Keterangan |
| --- | --- | --- |
| `value` | `T` | Hasil dekripsi **sebelum** dibulatkan |
| `ciphertext` | string | Base64 standar dari ciphertext yang disimpan atau dikirim server |
| `bytes` | number | Ukuran biner ciphertext |

| Metode dan jalur | Masukan | `data` |
| --- | --- | --- |
| `GET /catalog` | | `{ products, discounts }` |
| `GET /accounts` | | `Account[]` (`user_id`, `has_secret_key`) |
| `POST /accounts` | `{ user_id }` | `Account`. Membangkitkan kunci lalu memanggil Activate |
| `GET /accounts/{id}/balance` | | `Sealed<number>` (CheckBalance) |
| `POST /accounts/{id}/topup` | `{ amount }` | `Sealed<number>`, saldo baru |
| `POST /accounts/{id}/transact` | `{ product_id, discount_id, quantity }` | `{ transaction_id, total, balance }` |
| `GET /accounts/{id}/transactions` | | `Transaction[]` dengan `metadata: Sealed<{product_id, quantity, discount_id}>` dan `total` |
| `GET /accounts/{id}/keys` | | Berkas ekspor kunci (biner) |
| `POST /accounts/{id}/keys` | Berkas kunci | Mengimpor kunci |

Galat dikembalikan sebagai status 4xx dengan `{ "message": string }`. GUI menampilkannya apa adanya.

## API server

Dokumentasi lengkap (tipe, contoh, kode galat) dihasilkan dari anotasi di `cmd/server`: jalankan `scripts/docs.sh`, hasilnya HTML statis di `var/docs/`.

| Metode dan jalur | Layanan |
| --- | --- |
| `GET /catalog` | Katalog produk dan diskon |
| `POST /activate` | Activate |
| `GET /balance/{id}` | CheckBalance |
| `POST /topup` | Topup |
| `POST /transact` | Transact |
| `GET /transactions/{id}` | GetTransact |
| `POST /transact/batch` | Bonus SIMD: beberapa tagihan dalam satu ciphertext |

| Status | Arti |
| --- | --- |
| 200 | Berhasil |
| 400 | JSON, tipe, Base64, parameter, kunci, atau ciphertext tidak valid; produk atau diskon tidak ada; jumlah item batch di luar batas |
| 404 | Akun belum diaktifkan |
| 409 | Aktivasi ID yang sudah aktif |
| 500 | Galat server |

Permintaan yang ditolak tidak mengubah saldo maupun riwayat.

### Batch (SIMD)

`{ user_id, items: [{ product_id, discount_id }], quantities }` menghasilkan `{ user_id, count, totals }`. `quantities` dan `totals` masing-masing **satu** ciphertext: slot ke-i milik `items[i]`. Jumlah item 1 sampai jumlah slot (4096 pada `kecil`, 8192 pada `besar`); selebihnya ditolak 400, tidak dipecah. Harga, (1 − d), dan potongan pada slot sisa diisi nol, jadi slot sisa terdekripsi mendekati nol. Saldo dan riwayat tidak berubah. Server hanya membaca akun dan menghitung di luar kunci penyimpanan.

## Ciphertext: satuan, level, dan skala

Nominal, saldo, dan tagihan dienkripsi dalam rupiah di slot 0. Metadata adalah vektor [ID produk, jumlah, ID diskon] di slot 0 sampai 2.

Tagihan t = p × q × (1 − d) − k dihitung dengan dua perkalian ciphertext × ciphertext. Dengan L level teratas dan q_i prima ke-i:

| Operand | Level | Skala |
| --- | --- | --- |
| q (dari klien) | L | Δ |
| Enc(p) | L | q_L |
| q ⊗ p, lalu `MulRelin` dan `Rescale` | L − 1 | Δ |
| Enc(1 − d) | L − 1 | q_(L−1) |
| hasil ⊗ (1 − d), lalu `MulRelin` dan `Rescale` | L − 2 | Δ |
| ⊖ Enc(k) | L − 2 | Δ |

`MulRelin` menjalankan perkalian dan relinearization sekaligus; `Rescale` dipanggil eksplisit dan membagi dengan prima teratas yang tersisa. Karena tiap pengali dienkripsi pada skala prima yang akan membaginya, skala kembali tepat ke Δ. Sebelum ⊕ atau ⊖, operand yang levelnya lebih tinggi diturunkan dengan `DropLevel` (tanpa mengubah skala), dan skala yang berbeda ditolak. Saldo karena itu berada di level L sebelum pembelian pertama dan L − 2 sesudahnya, tanpa menambah kedalaman pada transaksi berikutnya.

Server mengenkripsi ketiga nilai katalog secara paralel (satu goroutine per nilai).

### Presisi

Galat CKKS tumbuh dengan besarnya tagihan: terukur sekitar 2×10⁻⁹ × tagihan pada `kecil` dan 3×10⁻¹⁰ × tagihan pada `besar`. Tagihan sampai beberapa juta rupiah tetap dalam 0,01; pada 13 juta, `kecil` bisa meleset sampai 0,03.

### Validasi

Pembaca biner Lattigo v6.2.0 tidak aman untuk masukan tak tepercaya: objek terpotong membuatnya berekursi sampai *stack overflow*, dan panjang palsu membuatnya mengalokasikan memori sebesar itu. Karena itu `internal/he` memeriksa lebih dulu bahwa ukuran dan semua byte di luar koefisien sama dengan objek kosong untuk parameter akun. Ini hanya memeriksa format: perubahan koefisien, atau kunci dari pasangan lain, tidak terdeteksi.

### Alat uji

- U07: `he.DepthChain(keys, nilai, pengali, langkah)` mencatat level, log2 skala, hasil dekripsi, dan penolakan pustaka. Dengan profil yang ada, tiga perkalian berhasil dan yang keempat ditolak `Rescale`.
- U09: `he.Bill` dan `he.Evaluate` menerima relinearization key sebagai argumen; beri kunci dari `he.Generate` lain.
- Pengukuran: `he.EncryptOperands` (enkripsi katalog) dan `he.Evaluate` (perkalian, relinearization, rescaling) bisa diukur terpisah.

## Menjalankan

Dari akar repo, di dua terminal:

```bash
go run ./cmd/server
```

```bash
cd web && npm install && VITE_MOCK=false npm run build && cd .. && go run ./cmd/client
```

Buka http://localhost:8081. Server menyimpan data di `var/server`, kunci akun ada di `var/client`. Profil parameter dipilih dengan `-profile kecil` (bawaan) atau `-profile besar`; profilnya ada di `configs/profiles.json`.

Untuk mengubah GUI sambil memakai layanan sungguhan, jalankan `VITE_MOCK=false npm run dev` di `web/`. Vite meneruskan `/api` ke http://localhost:8081.

## Menjalankan dengan Docker (pengujian lokal)

```bash
docker compose up -d --build                      # GUI di http://localhost:8081
NKASHOP_SERVER=http://localhost:8080 go test ./tests/...
NKASHOP_PROFILE=besar docker compose up -d        # klien memakai profil besar
docker compose down                               # data tetap; -v untuk menghapus
```

Kedua port hanya terbuka di mesin sendiri. Server tidak punya autentikasi, dan klien menyimpan secret key, jadi klien jangan di-host untuk orang lain.

## Menjalankan GUI dengan layanan tiruan

```bash
cd web && npm install && npm run dev
```

Layanan tiruan (`web/src/lib/mock.ts`) menyimpan data di memori dan memakai ciphertext acak. Nilai hasil dekripsi diberi selisih kecil agar tampilan angka mentah sesuai perilaku CKKS.
