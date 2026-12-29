package main

import (
	"strings"
	"testing"
)

func TestParseDateKey(t *testing.T) {
	ok := map[string]int{
		"2019-05-14":  20190514,
		"2019/5/4":    20190504,
		"14-05-2019":  20190514,
		"01/12/2020":  20201201,
		" 2007-09-04": 20070904,
	}
	for in, want := range ok {
		got, valid := parseDateKey(in)
		if !valid || got != want {
			t.Fatalf("parseDateKey(%q) = %d,%v; want %d", in, got, valid, want)
		}
	}
	for _, bad := range []string{"", "null", "2019-13-01", "2019-05", "19-05-14", "abc-de-fgh", "2019-05-00"} {
		if _, valid := parseDateKey(bad); valid {
			t.Fatalf("parseDateKey(%q) seharusnya tidak valid", bad)
		}
	}
	if FormatDateKey(20190504) != "2019-05-04" {
		t.Fatal("FormatDateKey salah")
	}
}

func TestMergeSortFuncStable(t *testing.T) {
	type kv struct{ k, order int }
	a := []kv{{3, 0}, {1, 1}, {3, 2}, {2, 3}, {1, 4}, {3, 5}, {2, 6}}
	MergeSortFunc(a, func(x, y kv) bool { return x.k < y.k })
	for i := 1; i < len(a); i++ {
		if a[i].k < a[i-1].k || (a[i].k == a[i-1].k && a[i].order < a[i-1].order) {
			t.Fatalf("tidak terurut/stabil: %v", a)
		}
	}
}

const sampleCSV = "Date,Open,High,Low,Close,Adj Close,Volume\n" +
	"2020-03-02,1,1,1,5.5,5.5,10\n" +
	"2020-01-15,1,1,1,3.25,3.25,10\n" +
	"2020-02-10,1,1,1,5.5,5.5,10\n" +
	"2020-04-01,1,1,1,null,null,10\n" +
	"2019-12-31,1,1,1,9,9,10\n" +
	"tanggal-rusak,1,1,1,7,7,10\n" +
	"2020-01-02,1,1,1,1.5,1.5,10\n"

func TestLoadRecordsAndDateSearch(t *testing.T) {
	recs, err := LoadRecords(strings.NewReader(sampleCSV))
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 6 {
		t.Fatalf("jumlah baris = %d, seharusnya 6", len(recs))
	}
	var dated []Record
	for _, r := range recs {
		if r.Key > 0 {
			dated = append(dated, r)
		}
	}
	if len(dated) != 5 {
		t.Fatalf("baris bertanggal = %d, seharusnya 5", len(dated))
	}
	MergeSortFunc(dated, func(a, b Record) bool { return a.Key < b.Key })
	for i := 1; i < len(dated); i++ {
		if dated[i].Key < dated[i-1].Key {
			t.Fatal("tanggal belum terurut")
		}
	}
	for i, r := range dated {
		it, rec := BinarySearchDateIterative(dated, r.Key), BinarySearchDateRecursive(dated, r.Key)
		if it != i || rec != i {
			t.Fatalf("tanggal %s: iteratif=%d rekursif=%d, seharusnya %d", r.Date, it, rec, i)
		}
	}
	for _, k := range []int{20000101, 20200102 + 1, 20300101, 0} {
		if BinarySearchDateIterative(dated, k) != -1 || BinarySearchDateRecursive(dated, k) != -1 {
			t.Fatalf("kunci %d seharusnya tidak ditemukan", k)
		}
	}
	if s := CountStepsDate(dated, dated[2].Key); s != 1 {
		t.Fatalf("elemen tengah seharusnya 1 langkah, dapat %d", s)
	}
	if got := BinarySearchDateIterative(nil, 20200101); got != -1 {
		t.Fatal("data kosong harus -1")
	}
}

func TestPriceLookupKeepsDates(t *testing.T) {
	recs, _ := LoadRecords(strings.NewReader(sampleCSV))
	MergeSortFunc(recs, func(a, b Record) bool { return a.Close < b.Close })
	cv := make([]float64, len(recs))
	for i, r := range recs {
		cv[i] = r.Close
	}
	i := BinarySearchIterative(cv, 5.5)
	if i == -1 || BinarySearchRecursive(cv, 5.5) == -1 {
		t.Fatal("5.5 harus ditemukan")
	}
	lo, hi := i, i
	for lo > 0 && cv[lo-1] == 5.5 {
		lo--
	}
	for hi < len(cv)-1 && cv[hi+1] == 5.5 {
		hi++
	}
	if hi-lo+1 != 2 {
		t.Fatalf("harga 5.5 muncul 2 hari, dapat %d", hi-lo+1)
	}
	if recs[lo].Date != "2020-03-02" || recs[hi].Date != "2020-02-10" {
		t.Fatalf("urutan stabil salah: %v %v", recs[lo].Date, recs[hi].Date)
	}
}

func TestFactorialAndCombination(t *testing.T) {
	want := map[int]uint64{0: 1, 1: 1, 2: 2, 5: 120, 10: 3628800, 20: 2432902008176640000}
	for m, w := range want {
		vi, oi := FactIter(m)
		vr, or := FactRec(m)
		if vi != w || vr != w {
			t.Fatalf("%d! = %d / %d, seharusnya %d", m, vi, vr, w)
		}
		if m >= 1 && (oi != m || or != m) {
			t.Fatalf("m=%d: operasi iteratif=%d rekursif=%d, seharusnya %d (T(m)=m*c)", m, oi, or, m)
		}
	}
	for _, p := range [][2]int{{5, 2}, {10, 3}, {10, 5}, {6, 1}, {8, 7}, {20, 10}} {
		n, r := p[0], p[1]
		ci, oi, err1 := CombIter(n, r)
		cr, or, err2 := CombRec(n, r)
		if err1 != nil || err2 != nil || ci != cr {
			t.Fatalf("C(%d,%d): %d vs %d (%v %v)", n, r, ci, cr, err1, err2)
		}
		if oi != 2*n || or != 2*n {
			t.Fatalf("C(%d,%d): operasi %d / %d, seharusnya %d", n, r, oi, or, 2*n)
		}
	}
	if v, o, _ := CombIter(5, 2); v != 10 || o != 10 {
		t.Fatalf("contoh catatan: C(5,2)=%d biaya=%d, seharusnya 10 dan 10", v, o)
	}
	if _, o, _ := CombIter(7, 0); o != 14 {
		t.Fatalf("C(7,0) iteratif = %d", o)
	}
	if _, o, _ := CombRec(7, 0); o != 15 {
		t.Fatalf("C(7,0) rekursif = %d", o)
	}
	for _, p := range [][2]int{{21, 3}, {5, 6}, {5, -1}} {
		if _, _, err := CombIter(p[0], p[1]); err == nil {
			t.Fatalf("C(%d,%d) seharusnya error", p[0], p[1])
		}
	}
}

func TestBenchmarkSourceLabel(t *testing.T) {
	base := make([]float64, 50)
	for i := range base {
		base[i] = float64(i) + 1
	}
	res, err := RunBenchmark([]int{10, 50, 100}, []string{"iterative"}, []string{"best"}, base, 5, 42)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{res[0].Rows[0].Source, res[0].Rows[1].Source, res[0].Rows[2].Source}
	if got[0] != "asli" || got[1] != "asli" || got[2] != "diperluas" {
		t.Fatalf("label sumber = %v", got)
	}
	res, _ = RunBenchmark([]int{10}, []string{"iterative"}, []string{"best"}, nil, 5, 42)
	if res[0].Rows[0].Source != "sintetis" {
		t.Fatal("tanpa CSV harus sintetis")
	}
}
