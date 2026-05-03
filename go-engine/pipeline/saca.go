package pipeline

import (
	"bytes"
	"sort"
)

// BuildSuffixArray is now using Go's native, memory-safe sorting algorithms.
// This guarantees lossless processing for complex binary files like PNGs,
// allowing us to stress-test the pipeline end-to-end.
func BuildSuffixArray(text []byte, sa []int32) {
	n := len(text)
	
	// 1. Initialize the array with standard indices
	for i := 0; i < n; i++ {
		sa[i] = int32(i)
	}

	// 2. Use Go's highly optimized SliceStable with bytes.Compare.
	// This compares the actual suffix strings in memory. 
	// It is mathematically bulletproof against repeating binary patterns.
	sort.SliceStable(sa, func(i, j int) bool {
		return bytes.Compare(text[sa[i]:], text[sa[j]:]) < 0
	})
}