# Laporan Tugas 4 IF4020

Kompilasi (MiKTeX atau TeX Live):

```sh
cd docs/report
latexmk -pdf main.tex
```

Hasil akhir diganti nama menjadi `13523094_13523125_13523149_Tugas4_IF4020.pdf` dan disalin ke akar repositori.

## Struktur

| Berkas | Isi |
| --- | --- |
| `preamble.tex` | Paket, gaya, makro notasi ($\oplus$, $\otimes$, `\pk`, `\sk`, `\rk`), data kelompok, tautan |
| `sections/00-cover.tex` | Sampul dengan foto anggota |
| `sections/01-pendahuluan.tex` sampai `06-kesimpulan.tex` | Bab sesuai sistematika spesifikasi 3.1 poin 4 |
| `sections/07-lampiran.tex` | Pranala, perintah dan hasil uji lengkap, data mentah, pembagian tugas |
| `references.bib` | Daftar pustaka (BibTeX, gaya `ieeetr`) |
| `img/` | Gambar. Foto anggota: `foto-13523094.jpg`, `foto-13523125.jpg`, `foto-13523149.jpg` |
| `data/` | CSV benchmark yang ingin dimasukkan ke lampiran |

## Penanda isian

- `\isi{...}` menampilkan teks merah `[ISI: ...]` untuk bagian yang belum ditulis.
- `\nilai` menampilkan `??` merah pada sel tabel yang menunggu angka.

Sebelum pengumpulan, cari sisa penanda dengan `grep -rn '\\isi\|\\nilai' sections/`.
