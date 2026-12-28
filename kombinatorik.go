package main

import "errors"

const MaxFact = 20

func FactIter(m int) (uint64, int) {
	res, putaran := uint64(1), 0
	for i := 1; i <= m; i++ {
		res *= uint64(i)
		putaran++
	}
	return res, putaran
}

func FactRec(m int) (uint64, int) {
	if m <= 1 {
		return 1, 1
	}
	v, calls := FactRec(m - 1)
	return uint64(m) * v, calls + 1
}

var errKomb = errors.New("syarat: 0 <= r <= n <= 20")

func CombIter(n, r int) (uint64, int, error) {
	if r < 0 || r > n || n > MaxFact {
		return 0, 0, errKomb
	}
	fn, a := FactIter(n)
	fr, b := FactIter(r)
	fnr, c := FactIter(n - r)
	return fn / (fr * fnr), a + b + c, nil
}

func CombRec(n, r int) (uint64, int, error) {
	if r < 0 || r > n || n > MaxFact {
		return 0, 0, errKomb
	}
	fn, a := FactRec(n)
	fr, b := FactRec(r)
	fnr, c := FactRec(n - r)
	return fn / (fr * fnr), a + b + c, nil
}
