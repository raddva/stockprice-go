package main

import (
	_ "embed"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
)

//go:embed index.html
var indexHTML []byte

const (
	maxSize    = 5_000_000
	maxSizes   = 40
	maxRepeats = 200_000
)

var (
	dataMu  sync.RWMutex
	dataset []float64  // harga 'close' dari CSV
	benchMu sync.Mutex // only 1 benchmark
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func currentBase() []float64 {
	dataMu.RLock()
	defer dataMu.RUnlock()
	return dataset
}

func handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(indexHTML)
}

// POST /api/upload  (multipart, field "file"; without "file" = clear)
func handleUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, 400, "form tidak valid")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		dataMu.Lock()
		dataset = nil
		dataMu.Unlock()
		writeJSON(w, 200, map[string]any{"count": 0})
		return
	}
	defer file.Close()
	prices, err := LoadClosePrices(file)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}
	dataMu.Lock()
	dataset = prices
	dataMu.Unlock()
	writeJSON(w, 200, map[string]any{"count": len(prices)})
}

type benchReq struct {
	Sizes    []int    `json:"sizes"`
	Algos    []string `json:"algos"`
	Scenario string   `json:"scenario"`
	Repeats  int      `json:"repeats"`
}

// POST /api/benchmark
func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	var req benchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "JSON tidak valid")
		return
	}
	if len(req.Sizes) == 0 || len(req.Sizes) > maxSizes {
		writeErr(w, 400, fmt.Sprintf("jumlah ukuran input harus 1-%d", maxSizes))
		return
	}
	for _, n := range req.Sizes {
		if n < 1 || n > maxSize {
			writeErr(w, 400, fmt.Sprintf("ukuran input harus 1-%d", maxSize))
			return
		}
	}
	if len(req.Algos) == 0 {
		writeErr(w, 400, "pilih minimal satu algoritma")
		return
	}
	for _, a := range req.Algos {
		if _, ok := algos[a]; !ok {
			writeErr(w, 400, "algoritma tidak dikenal: "+a)
			return
		}
	}
	if req.Repeats < 1 || req.Repeats > maxRepeats {
		writeErr(w, 400, fmt.Sprintf("pengulangan harus 1-%d", maxRepeats))
		return
	}
	sort.Ints(req.Sizes)

	benchMu.Lock()
	rows, err := RunBenchmark(req.Sizes, req.Algos, req.Scenario, currentBase(), req.Repeats, 42)
	benchMu.Unlock()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"rows":     rows,
		"scenario": req.Scenario,
		"source":   len(currentBase()),
	})
}

type searchReq struct {
	N      int      `json:"n"`
	Target *float64 `json:"target"`
}

// POST /api/search
func handleSearch(w http.ResponseWriter, r *http.Request) {
	var req searchReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, 400, "JSON tidak valid")
		return
	}
	if req.N < 1 || req.N > maxSize {
		writeErr(w, 400, fmt.Sprintf("jumlah data harus 1-%d", maxSize))
		return
	}
	data := BuildSortedData(req.N, currentBase(), 42)
	target := data[(len(data)-1)/2]
	if req.Target != nil {
		target = *req.Target
	}
	it := BinarySearchIterative(data, target)
	rec := BinarySearchRecursive(data, target)
	writeJSON(w, 200, map[string]any{
		"min": data[0], "max": data[len(data)-1],
		"target": target, "iterative": it, "recursive": rec, "found": it != -1,
	})
}

func post(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "use POST")
			return
		}
		h(w, r)
	}
}

func main() {
	addr := flag.String("addr", "localhost:8080", "address server")
	flag.Parse()

	mux := http.NewServeMux()
	mux.HandleFunc("/", handleIndex)
	mux.HandleFunc("/api/upload", post(handleUpload))
	mux.HandleFunc("/api/benchmark", post(handleBenchmark))
	mux.HandleFunc("/api/search", post(handleSearch))

	log.Printf("Go to http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
