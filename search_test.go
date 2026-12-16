package main

import (
	"math/rand"
	"testing"
)

func contains(arr []float64, x float64) bool {
	for _, v := range arr {
		if v == x {
			return true
		}
	}
	return false
}

func isSorted[T number](a []T) bool {
	for i := 1; i < len(a); i++ {
		if a[i] < a[i-1] {
			return false
		}
	}
	return true
}

func sameElements(a, b []float64) bool {
	if len(a) != len(b) {
		return false
	}
	count := map[float64]int{}
	for _, v := range a {
		count[v]++
	}
	for _, v := range b {
		count[v]--
	}
	for _, c := range count {
		if c != 0 {
			return false
		}
	}
	return true
}

func TestBinarySearchMatchesLinearScan(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 10, 101, 1000} {
		data := BuildSortedData(n, nil, 1)
		targets := []float64{-1, 0, 1e9}
		targets = append(targets, data...)
		for i := 0; i+1 < len(data); i++ {
			targets = append(targets, (data[i]+data[i+1])/2) // di antara dua nilai
		}
		for _, x := range targets {
			it := BinarySearchIterative(data, x)
			rec := BinarySearchRecursive(data, x)
			if it != rec {
				t.Fatalf("n=%d x=%v: iteratif=%d rekursif=%d", n, x, it, rec)
			}
			if contains(data, x) != (it != -1) {
				t.Fatalf("n=%d x=%v: acuan linear tidak sama (indeks=%d)", n, x, it)
			}
			if it != -1 && data[it] != x {
				t.Fatalf("n=%d x=%v: data[%d]=%v", n, x, it, data[it])
			}
		}
	}
}

func TestBinarySearchWithDuplicates(t *testing.T) {
	data := []float64{1, 1, 1, 2, 2, 3, 3, 3, 3, 5}
	for _, x := range []float64{1, 2, 3, 5} {
		it, rec := BinarySearchIterative(data, x), BinarySearchRecursive(data, x)
		if it != rec || it == -1 || data[it] != x {
			t.Fatalf("x=%v: iteratif=%d rekursif=%d", x, it, rec)
		}
	}
	for _, x := range []float64{0, 4, 6} {
		if BinarySearchIterative(data, x) != -1 || BinarySearchRecursive(data, x) != -1 {
			t.Fatalf("x=%v seharusnya tidak ditemukan", x)
		}
	}
}

func TestMergeSort(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	random := func(n, maxVal int) []float64 {
		a := make([]float64, n)
		for i := range a {
			a[i] = float64(rng.Intn(maxVal))
		}
		return a
	}
	asc := make([]float64, 100)
	desc := make([]float64, 100)
	same := make([]float64, 100)
	for i := range asc {
		asc[i] = float64(i)
		desc[i] = float64(100 - i)
		same[i] = 7
	}
	cases := map[string][]float64{
		"kosong":       {},
		"satu":         {5},
		"dua terbalik": {2, 1},
		"sudah urut":   asc,
		"terbalik":     desc,
		"semua sama":   same,
		"acak kembar":  random(1000, 50),
		"bukan 2^k":    random(4097, 100000),
	}
	for name, in := range cases {
		got := append([]float64(nil), in...)
		MergeSort(got)
		if !isSorted(got) {
			t.Errorf("%s: hasil tidak terurut", name)
		}
		if !sameElements(in, got) {
			t.Errorf("%s: elemen berubah setelah diurutkan", name)
		}
	}
}

func TestUniqueSortedInts(t *testing.T) {
	got := UniqueSortedInts([]int{100, 1, 10, 10, 1, 5})
	want := []int{1, 5, 10, 100}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("got %v want %v", got, want)
		}
	}
	if len(UniqueSortedInts(nil)) != 0 {
		t.Fatal("input kosong harus menghasilkan kosong")
	}
}

func TestBuildSortedData(t *testing.T) {
	base := []float64{10, 20, 30, 40, 50}

	small := BuildSortedData(3, base, 1)
	if len(small) != 3 || !isSorted(small) {
		t.Fatalf("sampel kecil tidak valid: %v", small)
	}
	for _, v := range small {
		if !contains(base, v) {
			t.Fatalf("nilai %v bukan data asli", v)
		}
	}

	big := BuildSortedData(500, base, 1)
	if len(big) != 500 || !isSorted(big) {
		t.Fatal("resample tidak valid")
	}
	if big[0] < 10*0.98 || big[len(big)-1] > 50*1.02 {
		t.Fatalf("harga keluar dari rentang wajar: %v .. %v", big[0], big[len(big)-1])
	}
}

func TestScenarioSteps(t *testing.T) {
	for _, n := range []int{1, 2, 3, 4, 7, 8, 100, 1000, 12345} {
		data := BuildSortedData(n, nil, 7)
		limit := FloorLog2(n) + 1

		if got := CountSteps(data, data[(n-1)/2]); got != 1 {
			t.Errorf("n=%d terbaik: %d langkah, seharusnya 1", n, got)
		}
		if got := CountSteps(data, data[n-1]+1); got != limit {
			t.Errorf("n=%d terburuk: %d langkah, seharusnya %d", n, got, limit)
		}
		for _, x := range data {
			if got := CountSteps(data, x); got < 1 || got > limit {
				t.Fatalf("n=%d x=%v: %d langkah di luar 1..%d", n, x, got, limit)
			}
		}
	}
}

func TestRunBenchmarkAllScenarios(t *testing.T) {
	sizes := []int{1, 10, 100}
	res, err := RunBenchmark(sizes, []string{"iterative", "recursive"},
		allScenarios, nil, 5, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 3 {
		t.Fatalf("ada %d skenario, seharusnya 3", len(res))
	}
	for i, name := range allScenarios {
		if res[i].Scenario != name || len(res[i].Rows) != len(sizes) {
			t.Fatalf("skenario %s tidak lengkap", name)
		}
		for j, row := range res[i].Rows {
			if row.Iterative == nil || row.Recursive == nil || row.Ratio == nil {
				t.Fatalf("%s n=%d: kolom waktu kosong", name, row.N)
			}
			n := sizes[j]
			switch name {
			case "best":
				if row.Steps != 1 {
					t.Errorf("best n=%d: langkah %v", n, row.Steps)
				}
			case "worst":
				if row.Steps != float64(FloorLog2(n)+1) {
					t.Errorf("worst n=%d: langkah %v", n, row.Steps)
				}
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
