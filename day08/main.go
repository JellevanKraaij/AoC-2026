package main

import (
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("part 1:", part1(input))
	// fmt.Println("part 2:", part2(input))
}

func part1(input string) string {
	lines := strings.Split(input, "\n")

	var seed string
	var start, length int

	fmt.Sscanf(lines[0], "Seed: %s", &seed)
	fmt.Sscanf(lines[1], "Password start: %d", &start)
	fmt.Sscanf(lines[2], "Password length: %d", &length)

	seedSlice := []byte(seed)
	for i := 0; len(seedSlice) < length+start; i++ {
		for _, c := range slices.Backward(seedSlice[i : 2*i+1]) {
			seedSlice = append(seedSlice, c)
		}
	}
	return string(seedSlice[start-1 : start+length-1])
}
