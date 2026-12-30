# Hasil Benchmark AKA — Interval Scheduling

Folder ini mengumpulkan seluruh file benchmark dan hasil visualisasi agar mudah diunggah ke Google Drive.

## Isi folder
- `benchmark.go`: kode sumber benchmark untuk integrasi ke project Go. File ini diberi build tag `ignore` agar tidak dianggap sebagai package Go terpisah ketika folder `hasil/` berada di dalam project. Untuk menjalankan benchmark dari menu aplikasi, salin isi file ini ke `internal/benchmark.go` pada struktur project yang menggunakan package `internal`, lalu hapus dua baris build tag di bagian paling atas.
- `plot_grafik.py`: script Python untuk membuat tiga grafik berdasarkan `runtime.csv`. Script ini membaca dan menyimpan file di folder yang sama.
- `runtime.csv`: hasil pengukuran benchmark (102 baris data).
- `grafik_runtime.png`: perbandingan running time iteratif dan rekursif pada tiga skenario.
- `grafik_skenario.png`: perbandingan running time antar skenario.
- `grafik_validasi_nlogn.png`: grafik normalisasi T(n)/(n log2 n).

## Cara membuat ulang grafik
Jalankan dari folder ini:

```bash
python plot_grafik.py
```

Pastikan Python serta library `pandas`, `numpy`, dan `matplotlib` sudah terpasang.

## Cara menjalankan benchmark dari aplikasi Go
`benchmark.go` di folder ini adalah salinan kode sumber untuk dokumentasi/pengumpulan. Integrasi yang dapat dieksekusi berada di `internal/benchmark.go` pada project utama, karena fungsi benchmark menggunakan tipe `Booking`, `SortIterative`, `SortRecursive`, `GreedyIterative`, dan `GreedyRecursive` dari package `internal`.

Dari root project utama, jalankan:

```bash
go test ./...
go run .
```

Pilih menu benchmark (menu nomor 2) untuk menghasilkan ulang `hasil/runtime.csv`.
