package main

import (
	"sort"
	"testing"
)

func TestBinarySearchMatchesStdlib(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 10, 101, 1000} {
		data := BuildSortedData(n, nil, 1)
		targets := []float64{-1, 0, 1e9}
		targets = append(targets, data...)
		for _, x := range targets {
			it := BinarySearchIterative(data, x)
			rec := BinarySearchRecursive(data, x)
			if it != rec {
				t.Fatalf("n=%d x=%v: iteratif=%d rekursif=%d", n, x, it, rec)
			}
			i := sort.SearchFloat64s(data, x)
			found := i < len(data) && data[i] == x
			if found != (it != -1) {
				t.Fatalf("n=%d x=%v: found=%v tapi indeks=%d", n, x, found, it)
			}
			if it != -1 && data[it] != x {
				t.Fatalf("n=%d x=%v: data[%d]=%v", n, x, it, data[it])
			}
		}
	}
}

func BenchmarkIterative(b *testing.B) {
	data := BuildSortedData(10000, nil, 1)
	for i := 0; i < b.N; i++ {
		sink = BinarySearchIterative(data, data[i%len(data)])
	}
}

func BenchmarkRecursive(b *testing.B) {
	data := BuildSortedData(10000, nil, 1)
	for i := 0; i < b.N; i++ {
		sink = BinarySearchRecursive(data, data[i%len(data)])
	}
}
