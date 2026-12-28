package main

func BinarySearchDateIterative(recs []Record, key int) int {
	low, high := 0, len(recs)-1
	for low <= high {
		mid := low + (high-low)/2
		switch {
		case recs[mid].Key == key:
			return mid
		case recs[mid].Key < key:
			low = mid + 1
		default:
			high = mid - 1
		}
	}
	return -1
}

func BinarySearchDateRecursive(recs []Record, key int) int {
	return binarySearchDateRec(recs, key, 0, len(recs)-1)
}

func binarySearchDateRec(recs []Record, key, low, high int) int {
	if low > high {
		return -1
	}
	mid := low + (high-low)/2
	if recs[mid].Key == key {
		return mid
	}
	if recs[mid].Key < key {
		return binarySearchDateRec(recs, key, mid+1, high)
	}
	return binarySearchDateRec(recs, key, low, mid-1)
}

func CountStepsDate(recs []Record, key int) int {
	low, high, steps := 0, len(recs)-1, 0
	for low <= high {
		steps++
		mid := low + (high-low)/2
		switch {
		case recs[mid].Key == key:
			return steps
		case recs[mid].Key < key:
			low = mid + 1
		default:
			high = mid - 1
		}
	}
	return steps
}
