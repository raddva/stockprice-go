package main

import (
	"math"
	"math/rand"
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
	return nil
}

// timeAlgo return rata-rata ns per pencarian. Diambil trial tercepat
func timeAlgo(fn searchFunc, data, targets []float64, repeats int) float64 {
	return 0
}

func round2(x float64) *float64 {
	v := math.Round(x*100) / 100
	return &v
}

// menjalankan benchmark untuk setiap input size
func RunBenchmark(sizes []int, selected []string, scenario string,
	base []float64, repeats int, seed int64) ([]Row, error) {
	return nil, nil
}
