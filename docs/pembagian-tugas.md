# Pembagian Tugas

Tenggat rilis: Sabtu, 5 Desember 2026 pukul 23.59 WIB. Pembagian dibuat per area kepemilikan, bukan per fase, supaya tiap orang bisa jalan paralel setelah kontrak API dibekukan.

## Kepemilikan

| Orang | Area | Direktori | Tugas utama |
| --- | --- | --- | --- |
| Anggota 1 | Kripto dan server | `internal/he/`, `cmd/server/` | Serialisasi dan validasi ciphertext Lattigo, evaluator tagihan (dua perkalian), endpoint lima layanan, penyimpanan berkas atomik, penolakan 400/404. Bonus SIMD. |
| Anggota 2 | Klien dan GUI | `cmd/client/`, `web/` | Pembangkitan dan penyimpanan kunci, ekspor/impor kunci, layanan lokal yang mengenkripsi dan mendekripsi, GUI lima layanan dengan pratinjau Base64 di samping hasil dekripsi, pemetaan ID ke bilangan bulat. |
| Anggota 3 | Pengujian dan dokumen | `tests/`, `scripts/`, `bench-results/`, `docs/`, `report/` | Skenario U01 sampai U10, benchmark dua profil, galat absolut dan relatif, median dan P95, ukuran artefak, README, dokumentasi API, laporan PDF. |

Anggota 3 tidak menunggu kode orang lain untuk menulis kerangka pengujian: pengujian memakai `internal/proto` dan fungsi publik dari `internal/he`.

## Jadwal

| Tanggal | Target |
| --- | --- |
| 1 Des | Kontrak API (`internal/proto`) dan profil parameter dibekukan bersama. Tiap orang mulai di areanya. |
| 2 Des | Server: Activate, CheckBalance, Topup. Klien: kunci dan layanan lokal. Pengujian: U01, U04. |
| 3 Des | Transact dan GetTransact. GUI lengkap. Integrasi pertama klien dan server. U05, U10. |
| 4 Des | U02, U03, U06 sampai U09. Benchmark dua profil dan lima rangkaian transaksi. Draf laporan. |
| 5 Des | Perbaikan bug, laporan PDF, README final, rilis GitHub, kirim formulir sebelum 23.59. Video dan bonus bila waktu cukup. |

## Status dan sisa pekerjaan

Implementasi pindah ke Go dengan Lattigo v6.2.0. Kerangka yang sudah jalan ujung ke ujung: lima endpoint server (`cmd/server`), penyimpanan berkas JSON atomik, penolakan 400/404/409, layanan lokal klien (`cmd/client`) dengan pembangkitan, ekspor, dan impor kunci, GUI yang tersambung ke layanan lokal, dua profil di `configs/profiles.json`, serta `internal/he/he_test.go` untuk contoh acuan 22000. Cara menjalankan ada di `docs/kontrak-gui.md`.

Kerangka ini **belum memenuhi** spesifikasi di beberapa titik. Daftar di bawah dikelompokkan per pemilik area.

### Anggota 1: kripto dan server

`internal/proto` sudah memuat `public_key` pada `Activate` serta `metadata` pada `Transact` dan `Transaction`. Klien sudah mengirim keduanya; server tinggal menyimpan dan mengembalikannya.

- [ ] `Transact` wajib memakai dua perkalian *ciphertext* × *ciphertext* (spesifikasi 2.4). Server mengenkripsi p, (1 − d), dan k dengan kunci publik pengguna, lalu menjalankan relinearization dan rescaling setelah tiap perkalian. `he.Bill` sekarang masih mengalikan dengan bilangan bulat polos, jadi harus ditulis ulang. Setelah itu, satuan sen dan syarat diskon persen bulat tidak lagi diperlukan.
- [ ] Penyelarasan level dan skala. Turunkan level ciphertext (1 − d) sebelum perkalian kedua, lalu selaraskan k, saldo, dan nominal topup dengan level tagihan. Profil perlu minimal tiga modulus, misalnya `LogQ [60, 40, 40]` dengan skala 2^40.
- [ ] `Activate` juga menerima dan menyimpan kunci publik (Tabel 2.2), karena server memakainya untuk mengenkripsi nilai katalog.
- [ ] `Transact` menerima ciphertext metadata, yaitu vektor [ID produk, kuantitas, ID diskon]. `GetTransact` mengembalikannya.
- [ ] Sediakan cara menguji U07 (batas kedalaman) dan U09 (kunci relinearization dari pasangan lain).

### Anggota 2: klien dan GUI

- [x] Kirim kunci publik saat `Activate`. Enkripsi dan kirim vektor metadata saat `Transact`. Dekripsi metadata dengan pembulatan ke bilangan bulat terdekat; nilai yang menyimpang lebih dari 0,01 ditolak. Selama server belum menyimpan metadata, klien memakai ciphertext kuantitas.
- [ ] Ekspor dan impor kunci sudah ada dalam satu berkas JSON berisi parameter, kunci rahasia, publik, dan relinearization. Tentukan apakah tetap satu berkas atau dipecah, lalu dokumentasikan di README.
- [x] Rapikan UX GUI: status sedang memuat per aksi, panel beli dengan langkah jumlah, rincian dan perkiraan total, peringatan saldo kurang sebelum membayar, pesan berhasil, struk tagihan setelah membeli, nominal cepat untuk isi saldo, penjelasan tampilan Cipherteks, dan peringatan bila kunci rahasia akun hilang.
- [ ] Opsional, di luar lima layanan wajib: membatalkan transaksi sebagai refund (server menambahkan ciphertext tagihan kembali ke saldo, riwayat ditandai Dibatalkan). Butuh endpoint baru dari Anggota 1.

### Anggota 3: pengujian dan dokumen

- [ ] Skenario U01 sampai U10 beserta masukan, langkah, hasil yang diharapkan, dan hasil aktual. Sertakan tangkapan layar GUI dan contoh JSON ciphertext.
- [ ] Benchmark dua profil: 5 pemanasan dan 30 pengukuran, waktu monotonik, median dan P95 (*nearest-rank*). Mencakup pembangkitan kunci, kriptografi klien, evaluasi server, dan *end-to-end*.
- [ ] Lima rangkaian transaksi per profil, dengan galat absolut dan relatif pada setiap perubahan saldo. Ukuran artefak dalam biner dan Base64.
- [ ] README: nama, tech stack, dependensi (Go, Lattigo v6.2.0, parameter), cara memakai GUI, kontrak REST API, cara mengulang pengujian. Laporan PDF `NIM1_NIM2_NIM3_Tugas4_IF4020.pdf`.

## Titik sinkronisasi

- Perubahan pada `internal/proto` dan `configs/profiles.json` diputuskan bertiga, karena memengaruhi semua area.
- Setiap orang mengerjakan di cabang sendiri (`server`, `client`, `tests`) dan membuka PR ke `main`. Orang lain meninjau.
- Integrasi klien dan server dilakukan sebelum 3 Des, supaya galat kontrak muncul lebih awal.

## Bonus (setelah semua wajib selesai)

| Bonus | Pemilik | Catatan |
| --- | --- | --- |
| SIMD batching (+7) | Anggota 1 | Endpoint tambahan, tanpa pembaruan saldo. Pengukuran dibuat Anggota 3. |
| Dokumentasi API (+3) | Anggota 3 | OpenAPI ditulis tangan dari `internal/proto`, di-host di GitHub Pages. |
| Video (+5) | Bertiga | Semua wajib tampil dan menjelaskan bagiannya. Diunggah ke YouTube publik. |
