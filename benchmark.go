package main

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

type searchFunc func([]float64, float64) int

var algos = map[string]searchFunc{
	"iterative": BinarySearchIterative,
	"recursive": BinarySearchRecursive,
}

var sink int

type Row struct {
	N         int      `json:"n"`
	Iterative *float64 `json:"iterative,omitempty"`
	Recursive *float64 `json:"recursive,omitempty"`
	Ratio     *float64 `json:"ratio,omitempty"` // recursive / iterative
}

func pickTargets(data []float64, scenario string, rng *rand.Rand) []float64 {
	n := len(data)
	switch scenario {
	case "best":
		return []float64{data[(n-1)/2]}
	case "worst":
		return []float64{data[n-1] + 1}
	default:
		t := make([]float64, 50)
		for i := range t {
			t[i] = data[rng.Intn(n)]
		}
		return t
	}
}

// timeAlgo return rata-rata ns per pencarian. Diambil trial tercepat
func timeAlgo(fn searchFunc, data, targets []float64, repeats int) float64 {
	const trials = 5
	best := math.MaxFloat64
	for t := 0; t < trials; t++ {
		s := 0
		start := time.Now()
		for r := 0; r < repeats; r++ {
			for _, x := range targets {
				s += fn(data, x)
			}
		}
		elapsed := time.Since(start)
		sink = s
		per := float64(elapsed.Nanoseconds()) / float64(repeats*len(targets))
		if per < best {
			best = per
		}
	}
	return best
}

func round2(x float64) *float64 {
	v := math.Round(x*100) / 100
	return &v
}

// menjalankan benchmark untuk setiap input size
func RunBenchmark(sizes []int, selected []string, scenario string,
	base []float64, repeats int, seed int64) ([]Row, error) {

	want := map[string]bool{}
	for _, a := range selected {
		want[a] = true
	}
	rng := rand.New(rand.NewSource(seed))
	rows := make([]Row, 0, len(sizes))

	for _, n := range sizes {
		data := BuildSortedData(n, base, seed)
		targets := pickTargets(data, scenario, rng)

		// validasi
		for _, x := range targets {
			if BinarySearchIterative(data, x) != BinarySearchRecursive(data, x) {
				return nil, fmt.Errorf("hasil berbeda untuk n=%d target=%v", n, x)
			}
		}

		row := Row{N: n}
		if want["iterative"] {
			row.Iterative = round2(timeAlgo(BinarySearchIterative, data, targets, repeats))
		}
		if want["recursive"] {
			row.Recursive = round2(timeAlgo(BinarySearchRecursive, data, targets, repeats))
		}
		if row.Iterative != nil && row.Recursive != nil && *row.Iterative > 0 {
			row.Ratio = round2(*row.Recursive / *row.Iterative)
		}
		rows = append(rows, row)
	}
	return rows, nil
}
