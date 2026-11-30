# Analisis Perbandingan Efisiensi Binary Search Iteratif dan Rekursif pada Pencarian Data Harga Penutupan Saham Harian

## Group 8 Members
|Nama|NIM|
|---|---|
|MUHAMMAD RABBANI AL-KAUTSAR|103012500121|
|NADYA AURADIVA|103012500282|

## Structure
```
.
├── main.go          # server HTTP + endpoint API (/api/upload, /api/benchmark, /api/search)
├── search.go        # algoritma (iteratif & rekursif)
├── benchmark.go     # running time measurement (ns) + best/worst/avg scenario
├── dataloader.go    # read CSV close price & prepare sorted data
├── index.html       # UI: input, tabel, grafik (Chart.js), demo searching (embed ke binary)
├── search_test.go   # test unit + go benchmark
├── go.mod
└── README.md
```

## Run
```bash
go run .            # http://localhost:8080
go test -v          # test
go test -bench .    # benchmark
go build -o stockprice  # generate file binary
```
*!! Grafik pakai Chart.js (CDN), perlu koneksi internet !!*

## Dataset
[Kaggle](https://www.kaggle.com/datasets/jacksoncrow/stock-market-dataset)
(folder `stocks/`, e.g. `AAPL.csv`) upload via sidebar.