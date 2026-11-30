package main

type searchFunc func([]float64, float64) int

var algos = map[string]searchFunc{
	"iterative": BinarySearchIterative,
	"recursive": BinarySearchRecursive,
}

var sink int
