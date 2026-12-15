package main

func CountSteps(arr []float64, target float64) int {
	low, high, steps := 0, len(arr)-1, 0
	for low <= high {
		steps++
		mid := low + (high-low)/2
		switch {
		case arr[mid] == target:
			return steps
		case arr[mid] < target:
			low = mid + 1
		default:
			high = mid - 1
		}
	}
	return steps
}

func FloorLog2(n int) int {
	k := 0
	for n > 1 {
		n /= 2
		k++
	}
	return k
}

func avgSteps(arr, targets []float64) float64 {
	total := 0
	for _, x := range targets {
		total += CountSteps(arr, x)
	}
	return float64(total) / float64(len(targets))
}
