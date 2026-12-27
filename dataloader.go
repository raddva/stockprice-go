package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"math/rand"
	"strconv"
	"strings"
)

type Record struct {
	Date  string  `json:"date"`
	Key   int     `json:"-"`
	Close float64 `json:"close"`
}

func parseDateKey(s string) (int, bool) {
	parts := strings.FieldsFunc(strings.TrimSpace(s), func(r rune) bool { return r == '-' || r == '/' })
	if len(parts) != 3 {
		return 0, false
	}
	var v [3]int
	for i, p := range parts {
		x, err := strconv.Atoi(p)
		if err != nil {
			return 0, false
		}
		v[i] = x
	}
	var y, m, d int
	switch {
	case len(parts[0]) == 4:
		y, m, d = v[0], v[1], v[2]
	case len(parts[2]) == 4:
		d, m, y = v[0], v[1], v[2]
	default:
		return 0, false
	}
	if y < 1 || m < 1 || m > 12 || d < 1 || d > 31 {
		return 0, false
	}
	return y*10000 + m*100 + d, true
}

func FormatDateKey(key int) string {
	return fmt.Sprintf("%04d-%02d-%02d", key/10000, key/100%100, key%100)
}

func LoadRecords(r io.Reader) ([]Record, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1

	header, err := cr.Read()
	if err != nil {
		return nil, errors.New("CSV kosong atau tidak valid")
	}
	idx, dateIdx := -1, -1
	for i, h := range header {
		h = strings.TrimSpace(strings.TrimPrefix(h, "\ufeff"))
		switch {
		case strings.EqualFold(h, "close") && idx < 0:
			idx = i
		case strings.EqualFold(h, "date") && dateIdx < 0:
			dateIdx = i
		}
	}
	if idx < 0 {
		return nil, errors.New("kolom 'Close' tidak ditemukan pada CSV")
	}

	var recs []Record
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

		row := Record{Close: round4(v)}
		if dateIdx >= 0 && dateIdx < len(rec) {
			if k, ok := parseDateKey(rec[dateIdx]); ok {
				row.Key = k
				row.Date = FormatDateKey(k)
			}
		}
		recs = append(recs, row)
	}
	if len(recs) == 0 {
		return nil, errors.New("tidak ada data close price yang valid")
	}
	return recs, nil
}

func LoadClosePrices(r io.Reader) ([]float64, error) {
	recs, err := LoadRecords(r)
	if err != nil {
		return nil, err
	}
	prices := make([]float64, len(recs))
	for i, x := range recs {
		prices[i] = x.Close
	}
	return prices, nil
}

func round4(x float64) float64 { return math.Round(x*1e4) / 1e4 }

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
			v := base[rng.Intn(len(base))]
			data[i] = round4(v * (1 + (rng.Float64()-0.5)*0.02))
		}
	default:
		for i := range data {
			data[i] = round4(1 + rng.Float64()*499)
		}
	}
	MergeSort(data)
	return data
}
