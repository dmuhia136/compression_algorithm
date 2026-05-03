package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"log"
	"os"
)

// InverseBWT performs the Last-to-First (LF) Mapping to reconstruct the original data.
func InverseBWT(bwt []byte, primaryIndex uint32) []byte {
	n := len(bwt)
	if n == 0 {
		return nil
	}

	// 1. Count frequencies to implicitly rebuild the "First Column"
	var counts [256]int
	for _, b := range bwt {
		counts[b]++
	}

	// 2. Calculate the bucket boundaries (Heads)
	var heads [256]int
	offset := 0
	for i := 0; i < 256; i++ {
		heads[i] = offset
		offset += counts[i]
	}

	// 3. Build the LF-Mapping array
	// next[i] points to the index in the BWT array that precedes bwt[i]
	next := make([]int, n)
	for i := 0; i < n; i++ {
		b := bwt[i]
		next[heads[b]] = i
		heads[b]++
	}

	// 4. Reconstruct the string backwards!
	original := make([]byte, n)
	curr := int(primaryIndex)
	for i := n - 1; i >= 0; i-- {
		original[i] = bwt[curr]
		curr = next[curr]
	}

	return original
}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run decode.go <your_file.bwt>")
		return
	}

	inputFile := os.Args[1]
	fmt.Printf("Analyzing %s...\n", inputFile)

	file, err := os.Open(inputFile)
	if err != nil {
		log.Fatalf("Failed to open file: %v", err)
	}
	defer file.Close()

	// 1. Read the 4-byte Primary Index header
	header := make([]byte, 4)
	if _, err := io.ReadFull(file, header); err != nil {
		log.Fatalf("Failed to read header: %v", err)
	}
	primaryIndex := binary.LittleEndian.Uint32(header)

	// 2. Read the rest of the BWT data payload
	bwtData, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("Failed to read BWT data: %v", err)
	}

	fmt.Printf("Extracted Primary Index: %d\n", primaryIndex)
	fmt.Println("Initiating LF-Mapping Matrix Reversal...")

	// 3. Execute the Inverse transform
	originalData := InverseBWT(bwtData, primaryIndex)

	// 4. Save the reconstructed file
	outputFile := "RESTORED_" + inputFile[:len(inputFile)-4] // Strip the .bwt
	err = os.WriteFile(outputFile, originalData, 0644)
	if err != nil {
		log.Fatalf("Failed to write restored file: %v", err)
	}

	fmt.Printf("Success! Data perfectly reconstructed to: %s\n", outputFile)
}