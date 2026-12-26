package main

type number interface {
	~int | ~float64
}

func MergeSort[T number](a []T) {
	MergeSortFunc(a, func(x, y T) bool { return x < y })
}

func MergeSortFunc[T any](a []T, less func(x, y T) bool) {
	n := len(a)
	if n < 2 {
		return
	}
	buf := make([]T, n)
	src, dst := a, buf

	for width := 1; width < n; width *= 2 {
		for lo := 0; lo < n; lo += 2 * width {
			mid := min(lo+width, n)
			hi := min(lo+2*width, n)

			i, j, k := lo, mid, lo
			for i < mid && j < hi {
				if less(src[j], src[i]) {
					dst[k] = src[j]
					j++
				} else {
					dst[k] = src[i]
					i++
				}
				k++
			}
			for i < mid {
				dst[k] = src[i]
				i++
				k++
			}
			for j < hi {
				dst[k] = src[j]
				j++
				k++
			}
		}
		src, dst = dst, src
	}

	if &src[0] != &a[0] {
		for i := range a {
			a[i] = src[i]
		}
	}
}

func UniqueSortedInts(a []int) []int {
	out := make([]int, len(a))
	copy(out, a)
	MergeSort(out)
	if len(out) == 0 {
		return out
	}
	w := 1
	for i := 1; i < len(out); i++ {
		if out[i] != out[w-1] {
			out[w] = out[i]
			w++
		}
	}
	return out[:w]
}
