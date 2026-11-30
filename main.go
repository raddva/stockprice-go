package main

import (
	_ "embed"
	"encoding/json"
	"net/http"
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

type benchReq struct {
	Sizes    []int    `json:"sizes"`
	Algos    []string `json:"algos"`
	Scenario string   `json:"scenario"`
	Repeats  int      `json:"repeats"`
}

func main() {

}
