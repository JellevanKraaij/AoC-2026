package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"slices"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

var convert = map[rune]int{
	'r': 6, // red
	'o': 1, // orange
	'y': 2, // yellow
	'g': 3, // green
	'b': 4, // blue
	'v': 5, // violet
}

func parseInput(input string) []int {
	input = strings.TrimSpace(input)
	colors := make([]int, 0, len(input))
	for _, c := range input {
		colors = append(colors, convert[c])
	}
	return colors
}

func runProgram(program []int) int {
	position := convert['r'] // start at red
	totalSteps := 0
	for _, instruction := range program {

		var distance int
		if position < instruction {
			distance = instruction - position
		} else {
			distance = len(convert) - (position - instruction)
		}
		totalSteps += distance
		position = instruction
	}
	return totalSteps
}

func part1(input string) int {
	program := parseInput(input)
	return runProgram(program)
}

func part2(input string) int {
	program := parseInput(input)

	slices.SortFunc(program, func(a, b int) int {
		return cmp.Compare(b, a)
	})

	return runProgram(program)
}
