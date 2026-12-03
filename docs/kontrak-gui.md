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

## Satuan uang di ciphertext

Nominal, saldo, dan tagihan dienkripsi dalam sen (1/100 rupiah). Server menghitung t = q × p × (100 − r) − 100k, dengan r diskon dalam persen bulat. Karena semua pengalinya bilangan bulat, perkalian di Lattigo tidak memakan level dan tidak mengubah skala, jadi saldo bisa dikurangi tagihan berkali-kali tanpa rescale. Akibatnya katalog hanya menerima diskon persen bulat. Layanan lokal membagi hasil dekripsi dengan 100 sebelum mengirimnya ke GUI.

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

## Menjalankan GUI dengan layanan tiruan

```bash
cd web && npm install && npm run dev
```

Layanan tiruan (`web/src/lib/mock.ts`) menyimpan data di memori dan memakai ciphertext acak. Nilai hasil dekripsi diberi selisih kecil agar tampilan angka mentah sesuai perilaku CKKS.
