# Analisis Perbandingan Efisiensi Binary Search Iteratif dan Rekursif pada Pencarian Data Harga Penutupan Saham Harian

## Anggota Kelompok 8
|Nama|NIM|
|---|---|
|MUHAMMAD RABBANI AL-KAUTSAR|103012500121|
|NADYA AURADIVA|103012500282|

# Binary Search Iteratif vs Rekursif — Data Saham (Go)

## Struktur
```
.
├── main.go          # server HTTP + endpoint API (/api/upload, /api/benchmark, /api/search)
├── search.go        # algoritma binary search iteratif & rekursif
├── sort.go          # MergeSort manual (tanpa paket "sort") + buang duplikat
├── steps.go         # penghitung langkah, untuk memverifikasi kasus terbaik/terburuk
├── benchmark.go     # ukur running time (ns) untuk skenario terbaik, rata-rata, terburuk
├── dataloader.go    # baca CSV close price & siapkan data terurut
├── index.html       # UI: input, tabel, grafik, demo pencarian (di-embed ke binary)
├── chart.umd.js     # Chart.js 4.4.1 (MIT), di-embed agar jalan tanpa internet
├── search_test.go   # unit test + go benchmark
├── go.mod
└── README.md
```

## Running
```bash
go run .            # lalu buka http://localhost:8080
go test -v          # uji kebenaran algoritma, sorting, dan skenario
go test -bench .    # benchmark bawaan Go
go build -o bsaham  # hasilkan satu file binary
```

## Dataset
CSV format Kaggle (kolom `Date, Open, High, Low, Close, ...`),
contoh: folder `stocks/` di [Kaggle](https://www.kaggle.com/datasets/jacksoncrow/stock-market-dataset)
Hanya kolom **Close** yang dipakai. Upload lewat sidebar.

Jika ukuran input lebih besar dari jumlah baris CSV, data diperbanyak dengan mengambil ulang
harga asli dengan variasi kecil ±1% (aplikasi menampilkan catatan saat ini terjadi).

## Skenario pengujian
| Skenario | Target pencarian | Langkah | Kelas |
|---|---|---|---|
| Terbaik | elemen tepat di tengah | 1 | O(1) |
| Rata-rata | 100 harga acak yang ada di data | sekitar log₂ n − 1 | O(log n) |
| Terburuk | nilai lebih besar dari maksimum (tidak ada) | ⌊log₂ n⌋ + 1 | O(log n) |

Pilihan "Semua" menjalankan ketiganya sekaligus pada data yang sama, masing-masing dengan
tabel dan grafik. Kolom "Langkah" dihitung pasti (bebas noise), sehingga cocok untuk
memverifikasi analisis kompleksitas di laporan.

## Sorting manual
Binary search butuh data terurut. Pengurutan memakai **bottom-up merge sort** buatan sendiri
(`sort.go`, O(n log n), iteratif). Tidak ada `import "sort"` maupun `"slices"` di kode.

## Pemenuhan kebutuhan aplikasi
1. Antarmuka utama — `index.html` (disajikan `main.go`)
2. Pilih iteratif/rekursif — checkbox "Algoritma"
3. Tentukan input size — kolom "Ukuran input"
4. Tabel perbandingan running time — tab Benchmark
5. Grafik running time — Chart.js di tab Benchmark
