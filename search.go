package main

// Binary Search iteratif dan rekursif pada slice terurut secara ascending
// Both return indeks target, or -1 jika tidak ditemukan.

// Kompleksitas waktu : O(log n) for both
// Kompleksitas ruang : iteratif O(1), rekursif O(log n) (call stack)

// BinarySearchIterative: versi iteratif
func BinarySearchIterative(arr []float64, target float64) int {
	low, high := 0, len(arr)-1
	for low <= high {
		mid := low + (high-low)/2
		switch {
		case arr[mid] == target:
			return mid
		case arr[mid] < target:
			low = mid + 1
		default:
			high = mid - 1
		}
	}
	return -1
}

// BinarySearchRecursive: versi rekursif
func BinarySearchRecursive(arr []float64, target float64) int {
	return binarySearchRec(arr, target, 0, len(arr)-1)
}

func binarySearchRec(arr []float64, target float64, low, high int) int {
	if low > high {
		return -1
	}
	mid := low + (high-low)/2
	if arr[mid] == target {
		return mid
	}
	if arr[mid] < target {
		return binarySearchRec(arr, target, mid+1, high)
	}
	return binarySearchRec(arr, target, low, mid-1)
}
