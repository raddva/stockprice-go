package main

import (
	"encoding/csv"
	"errors"
	"io"
	"math"
	"math/rand"
	"sort"
	"strconv"
	"strings"
)

// LoadClosePrices reas csv, return close price
func LoadClosePrices(r io.Reader) ([]float64, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	header, err := cr.Read()
	if err != nil {
		return nil, errors.New("CSV kosong atau tidak valid")
	}
	idx := -1
	for i, h := range header {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))
		if strings.EqualFold(h, "close") {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, errors.New("kolom 'Close' tidak ditemukan pada CSV")
	}

	var prices []float64
	for {
		rec, err := cr.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if idx >= len(rec) {
			continue
		}
		v, err := strconv.ParseFloat(strings.TrimSpace(rec[idx]), 64)
		if err != nil {
			continue
		}
		prices = append(prices, v)
	}
	if len(prices) == 0 {
		return nil, errors.New("tidak ada data close price yang valid")
	}
	return prices, nil
}

func round4(x float64) float64 { return math.Round(x*1e4) / 1e4 }

// Binary search, return sorted (by close)
func BuildSortedData(n int, base []float64, seed int64) []float64 {
	rng := rand.New(rand.NewSource(seed))
	data := make([]float64, n)
	switch {
	case len(base) >= n:
		perm := rng.Perm(len(base))
		for i := 0; i < n; i++ {
			data[i] = base[perm[i]]
		}
	case len(base) > 0:
		for i := range data {
			data[i] = round4(base[rng.Intn(len(base))] + (rng.Float64() - 0.5))
		}
	default:
		for i := range data {
			data[i] = round4(1 + rng.Float64()*499)
		}
	}
	sort.Float64s(data)
	return data
}
