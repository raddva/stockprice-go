package main

import (
	_ "embed"
)

//go:embed index.html
var indexHTML []byte

const (
	maxSize    = 5_000_000
	maxSizes   = 40
	maxRepeats = 200_000
)

func main() {

}
