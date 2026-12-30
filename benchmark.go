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
var allScenarios = []string{"best", "average", "worst"}

type Row struct {
	N         int      `json:"n"`
	Iterative *float64 `json:"iterative,omitempty"`
	Recursive *float64 `json:"recursive,omitempty"`
	Ratio     *float64 `json:"ratio,omitempty"`
	Steps     float64  `json:"steps"`
	Source    string   `json:"source"`
}

type ScenarioResult struct {
	Scenario string `json:"scenario"`
	Rows     []Row  `json:"rows"`
}

func pickTargets(data []float64, scenario string, rng *rand.Rand) []float64 {
	n := len(data)
	switch scenario {
	case "best":
		return []float64{data[(n-1)/2]}
	case "worst":
		return []float64{data[n-1] + 1}
	default:
		t := make([]float64, 100)
		for i := range t {
			t[i] = data[rng.Intn(n)]
		}
		return t
	}
}

const (
	minWindow = 20 * time.Millisecond
	maxReps   = 1 << 26
)

func runOnce(fn searchFunc, data, targets []float64, reps int) time.Duration {
	s := 0
	start := time.Now()
	for r := 0; r < reps; r++ {
		for _, x := range targets {
			s += fn(data, x)
		}
	}
	elapsed := time.Since(start)
	sink = s
	return elapsed
}

func timeAlgo(fn searchFunc, data, targets []float64, repeats int) float64 {
	const trials = 5

	reps := repeats
	for reps < maxReps && runOnce(fn, data, targets, reps) < minWindow {
		reps *= 4
	}

	best := math.MaxFloat64
	for t := 0; t < trials; t++ {
		elapsed := runOnce(fn, data, targets, reps)
		per := float64(elapsed.Nanoseconds()) / float64(reps*len(targets))
		if per < best {
			best = per
		}
	}
	return best
}

func dataSource(n int, base []float64) string {
	switch {
	case len(base) == 0:
		return "sintetis"
	case len(base) >= n:
		return "asli"
	default:
		return "diperluas"
	}
}

func round2(x float64) float64 { return math.Round(x*100) / 100 }

func ptr(x float64) *float64 { return &x }

func verify(data, targets []float64, scenario string) error {
	for _, x := range targets {
		it := BinarySearchIterative(data, x)
		rec := BinarySearchRecursive(data, x)
		if it != rec {
			return fmt.Errorf("hasil berbeda (n=%d, target=%v): iteratif=%d rekursif=%d",
				len(data), x, it, rec)
		}
		if scenario == "worst" {
			if it != -1 {
				return fmt.Errorf("skenario terburuk seharusnya tidak ditemukan (n=%d)", len(data))
			}
		} else if it == -1 || data[it] != x {
			return fmt.Errorf("target %v seharusnya ditemukan (n=%d)", x, len(data))
		}
	}
	return nil
}

func RunBenchmark(sizes []int, selected, scenarios []string,
	base []float64, repeats int, seed int64) ([]ScenarioResult, error) {

	want := map[string]bool{}
	for _, a := range selected {
		want[a] = true
	}
	rng := rand.New(rand.NewSource(seed))

	results := make([]ScenarioResult, len(scenarios))
	for i, s := range scenarios {
		results[i] = ScenarioResult{Scenario: s, Rows: make([]Row, 0, len(sizes))}
	}

	for _, n := range sizes {
		data := BuildSortedData(n, base, seed)
		source := dataSource(n, base)

		for i, scn := range scenarios {
			targets := pickTargets(data, scn, rng)
			if err := verify(data, targets, scn); err != nil {
				return nil, err
			}

			row := Row{N: n, Steps: round2(avgSteps(data, targets)), Source: source}
			if want["iterative"] {
				row.Iterative = ptr(round2(timeAlgo(BinarySearchIterative, data, targets, repeats)))
			}
			if want["recursive"] {
				row.Recursive = ptr(round2(timeAlgo(BinarySearchRecursive, data, targets, repeats)))
			}
			if row.Iterative != nil && row.Recursive != nil && *row.Iterative > 0 {
				row.Ratio = ptr(round2(*row.Recursive / *row.Iterative))
			}
			results[i].Rows = append(results[i].Rows, row)
		}
	}
	return results, nil
}
