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

type coord struct {
	x, y int
}

func parseInput(input string) []string {
	return strings.Fields(input)
}

func isSquare(forestMap []string, x, y, size, rot int) bool {
	corners := [4]coord{
		{x + rot, y},
		{x + size, y + rot},
		{x + size - rot, y + size},
		{x, y + size - rot},
	}

	for _, corner := range corners {
		if forestMap[corner.y][corner.x] != '#' {
			return false
		}
	}
	return true
}

func part1(input string) int {
	forestMap := parseInput(input)

	totalSquares := 0
	for y, row := range forestMap {
		for x := range row {
			searchRange := min(len(forestMap)-y, len(forestMap[0])-x)
			for size := 1; size < searchRange; size++ {
				if isSquare(forestMap, x, y, size, 0) {
					totalSquares++
				}
			}
		}
	}
	return totalSquares
}

func part2(input string) int {
	forestMap := parseInput(input)

	totalSquares := 0
	for y, row := range forestMap {
		for x := range row {
			maxSize := min(len(forestMap)-y, len(forestMap[0])-x)
			for size := 1; size < maxSize; size++ {
				for rot := 0; rot < size; rot++ {
					if isSquare(forestMap, x, y, size, rot) {
						totalSquares++
					}
				}
			}
		}
	}
	return totalSquares
}
