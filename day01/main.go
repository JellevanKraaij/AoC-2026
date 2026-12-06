package main

import (
	"cmp"
	_ "embed"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

//go:embed input.txt
var input string

func main() {
	fmt.Println("part 1:", part1(input))
	fmt.Println("part 2:", part2(input))
}

func parseNumbers(input string) []int {
	fields := strings.Fields(input)
	numbers := make([]int, 0, len(fields))
	for _, f := range fields {
		n, err := strconv.Atoi(f)
		if err != nil {
			panic(err)
		}
		numbers = append(numbers, n)
	}
	return numbers
}

func countOccurrences(numbers []int) map[int]int {
	counts := make(map[int]int)
	for _, n := range numbers {
		counts[n]++
	}
	return counts
}

func product(numbers []int) int {
	result := 1
	for _, n := range numbers {
		result *= n
	}
	return result
}

func part1(input string) int {
	idCounts := countOccurrences(parseNumbers(input))

	ids := slices.Collect(maps.Keys(idCounts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(idCounts[b], idCounts[a])
	})

	return product(ids[:3])
}

func part2(input string) int {
	idCounts := countOccurrences(parseNumbers(input))

	ids := slices.Collect(maps.Keys(idCounts))
	slices.SortFunc(ids, func(a, b int) int {
		return cmp.Compare(idCounts[a], idCounts[b])
	})

	return product(ids[:3])
}
