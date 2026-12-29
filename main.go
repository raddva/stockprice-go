package main

import (
	"embed"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"sync"
)

//go:embed web/*
var webFS embed.FS

const (
	maxSize    = 5_000_000
	maxSizes   = 40
	maxRepeats = 200_000
)

var (
	dataMu  sync.RWMutex
	dataset []float64
	byDate  []Record
	byClose []Record
	closes  []float64
	benchMu sync.Mutex
)

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

func currentBase() []float64 {
	dataMu.RLock()
	defer dataMu.RUnlock()
	return dataset
}

func decodeJSON[T any](w http.ResponseWriter, r *http.Request, dst *T) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeErr(w, 400, "JSON tidak valid")
		return false
	}
	return true
}

func post(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			writeErr(w, http.StatusMethodNotAllowed, "gunakan POST")
			return
		}
		h(w, r)
	}
}

func handleUpload(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		writeErr(w, 400, "form tidak valid")
		return
	}
	file, _, err := r.FormFile("file")
	if err != nil {
		dataMu.Lock()
		dataset, byDate, byClose, closes = nil, nil, nil, nil
		dataMu.Unlock()
		writeJSON(w, 200, map[string]any{"count": 0, "dated": 0})
		return
	}
	defer file.Close()

	recs, err := LoadRecords(file)
	if err != nil {
		writeErr(w, 400, err.Error())
		return
	}

	prices := make([]float64, len(recs))
	dated := make([]Record, 0, len(recs))
	for i, x := range recs {
		prices[i] = x.Close
		if x.Key > 0 {
			dated = append(dated, x)
		}
	}
	MergeSortFunc(dated, func(a, b Record) bool { return a.Key < b.Key })

	closeOrder := make([]Record, len(recs))
	copy(closeOrder, recs)
	MergeSortFunc(closeOrder, func(a, b Record) bool { return a.Close < b.Close })

	closeVals := make([]float64, len(closeOrder))
	for i, x := range closeOrder {
		closeVals[i] = x.Close
	}

	dataMu.Lock()
	dataset, byDate, byClose, closes = prices, dated, closeOrder, closeVals
	dataMu.Unlock()

	writeJSON(w, 200, map[string]any{"count": len(prices), "dated": len(dated)})
}

func handleLookup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		By    string   `json:"by"`
		Date  string   `json:"date"`
		Price *float64 `json:"price"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}

	dataMu.RLock()
	bd, bc, cv := byDate, byClose, closes
	dataMu.RUnlock()
	if len(bc) == 0 {
		writeErr(w, 400, "unggah CSV dulu: pencarian ini memakai data asli")
		return
	}

	switch req.By {
	case "date":
		if len(bd) == 0 {
			writeErr(w, 400, "CSV tidak punya kolom Date yang bisa dibaca")
			return
		}
		key, ok := parseDateKey(req.Date)
		if !ok {
			writeErr(w, 400, "format tanggal tidak valid, contoh: 2019-05-14")
			return
		}
		it := BinarySearchDateIterative(bd, key)
		out := map[string]any{
			"by": "date", "n": len(bd), "query": FormatDateKey(key),
			"first": bd[0].Date, "last": bd[len(bd)-1].Date,
			"iterative": it, "recursive": BinarySearchDateRecursive(bd, key),
			"found": it != -1, "steps": CountStepsDate(bd, key),
		}
		if it != -1 {
			out["record"] = bd[it]
		}
		writeJSON(w, 200, out)

	case "price":
		if req.Price == nil {
			writeErr(w, 400, "isi harga yang dicari")
			return
		}
		x := *req.Price
		it := BinarySearchIterative(cv, x)
		out := map[string]any{
			"by": "price", "n": len(cv), "query": x,
			"min": cv[0], "max": cv[len(cv)-1],
			"iterative": it, "recursive": BinarySearchRecursive(cv, x),
			"found": it != -1, "steps": CountSteps(cv, x),
		}
		if it != -1 {
			lo, hi := it, it
			for lo > 0 && cv[lo-1] == x {
				lo--
			}
			for hi < len(cv)-1 && cv[hi+1] == x {
				hi++
			}
			dates := make([]string, 0, min(10, hi-lo+1))
			for i := lo; i <= hi && len(dates) < 10; i++ {
				if bc[i].Date != "" {
					dates = append(dates, bc[i].Date)
				}
			}
			out["matches"] = hi - lo + 1
			out["dates"] = dates
		}
		writeJSON(w, 200, out)

	default:
		writeErr(w, 400, "pilih pencarian berdasarkan date atau price")
	}
}

func handleKomb(w http.ResponseWriter, r *http.Request) {
	var req struct {
		N int `json:"n"`
		R int `json:"r"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	if req.N < 0 || req.N > MaxFact || req.R < 0 || req.R > req.N {
		writeErr(w, 400, fmt.Sprintf("syarat: 0 <= r <= n <= %d (21! sudah overflow uint64)", MaxFact))
		return
	}
	fi, fiOps := FactIter(req.N)
	_, frOps := FactRec(req.N)
	ci, ciOps, _ := CombIter(req.N, req.R)
	_, crOps, _ := CombRec(req.N, req.R)
	writeJSON(w, 200, map[string]any{
		"n": req.N, "r": req.R, "nr": req.N - req.R,
		"fact": map[string]any{"value": fi, "iterOps": fiOps, "recOps": frOps},
		"comb": map[string]any{"value": ci, "iterOps": ciOps, "recOps": crOps, "twoN": 2 * req.N},
	})
}

func scenariosFor(s string) ([]string, bool) {
	switch s {
	case "", "all":
		return allScenarios, true
	case "best", "average", "worst":
		return []string{s}, true
	default:
		return nil, false
	}
}

func handleBenchmark(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Sizes    []int    `json:"sizes"`
		Algos    []string `json:"algos"`
		Scenario string   `json:"scenario"`
		Repeats  int      `json:"repeats"`
	}
	if !decodeJSON(w, r, &req) {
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
	scenarios, ok := scenariosFor(req.Scenario)
	if !ok {
		writeErr(w, 400, "skenario tidak dikenal: "+req.Scenario)
		return
	}

	sizes := UniqueSortedInts(req.Sizes)
	base := currentBase()

	benchMu.Lock()
	results, err := RunBenchmark(sizes, req.Algos, scenarios, base, req.Repeats, 42)
	benchMu.Unlock()
	if err != nil {
		writeErr(w, 500, err.Error())
		return
	}
	writeJSON(w, 200, map[string]any{
		"results":  results,
		"source":   len(base),
		"extended": len(base) > 0 && sizes[len(sizes)-1] > len(base),
	})
}

func handleSearch(w http.ResponseWriter, r *http.Request) {
	var req struct {
		N      int      `json:"n"`
		Target *float64 `json:"target"`
	}
	if !decodeJSON(w, r, &req) {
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
	writeJSON(w, 200, map[string]any{
		"min": data[0], "max": data[len(data)-1], "target": target,
		"iterative": BinarySearchIterative(data, target),
		"recursive": BinarySearchRecursive(data, target),
		"found":     BinarySearchIterative(data, target) != -1,
	})
}

func main() {
	addr := flag.String("addr", "localhost:8080", "alamat server")
	flag.Parse()

	subFS, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.FS(subFS)))
	mux.HandleFunc("/api/upload", post(handleUpload))
	mux.HandleFunc("/api/benchmark", post(handleBenchmark))
	mux.HandleFunc("/api/search", post(handleSearch))
	mux.HandleFunc("/api/lookup", post(handleLookup))
	mux.HandleFunc("/api/kombinatorik", post(handleKomb))

	log.Printf("Buka http://%s", *addr)
	log.Fatal(http.ListenAndServe(*addr, mux))
}
