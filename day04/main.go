package main

import (
	_ "embed"
	"fmt"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

func isEqualAndFill(sequence []byte, chunk string) bool {
	for i := range len(chunk) {
		if chunk[i] == '?' {
			continue
		}
		if sequence[i] == '?' {
			sequence[i] = chunk[i]
		}
		if sequence[i] != chunk[i] {
			return false
		}
	}
	return true
}

func isSequenceValid(barcode string, seqLen int) bool {
	sequence := []byte(barcode[:seqLen])
	for start := seqLen; start < len(barcode); start += seqLen {
		end := min(start+seqLen, len(barcode))
		if !isEqualAndFill(sequence, barcode[start:end]) {
			return false
		}
	}
	// fmt.Printf("repeating sequence found [%s] for \"%s\"\n", sequence, barcode)
	return true
}

func findShortestSequence(barcode string) int {
	for seqLen := 1; ; seqLen++ {
		if isSequenceValid(barcode, seqLen) {
			return seqLen
		}
	}
}

func part1(input string) int {
	barcodes := strings.Fields(input)

	total := 0
	for _, barcode := range barcodes {
		total += findShortestSequence(barcode)
	}
	return total
}

func part2(input string) int {
	barcode := strings.Join(strings.Fields(input), "")
	return findShortestSequence(barcode)
}
