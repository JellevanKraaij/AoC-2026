package main

import (
	"strings"
	"testing"
)

type testCase struct {
	name  string
	input string
	want  int
}

// grid joins rows into a multi-line puzzle input.
func grid(rows ...string) string {
	return strings.Join(rows, "\n")
}

func runTests(t *testing.T, fn func(string) int, tests []testCase) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := fn(test.input); got != test.want {
				t.Errorf("got %d, want %d", got, test.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	runTests(t, part1, []testCase{
		// one square each
		{"one a", grid(
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		), 1},
		{"one b", grid(
			".#..#",
			".....",
			".....",
			".#..#",
			".....",
		), 1},
		{"one c", grid(
			".....",
			".....",
			".##..",
			".##..",
			".....",
		), 1},
		{"one d", grid(
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		), 1},

		// two squares each
		{"two a", grid(
			"#..#",
			".##.",
			".##.",
			"#..#",
		), 2},
		{"two b", grid(
			"#...#",
			".....",
			"..#.#",
			".....",
			"#.#.#",
		), 2},
		{"two c", grid(
			"#...#..",
			".......",
			"..#...#",
			".......",
			"#...#..",
			".......",
			"..#...#",
		), 2},
		{"two d", grid(
			".##..",
			".##.#",
			".....",
			"#.##.",
			"..##.",
		), 2},

		// larger counts
		{"five", grid(
			"#.#.#",
			".....",
			"#.#.#",
			".....",
			"#.#.#",
		), 5},
		{"full", grid(
			"#####",
			"#####",
			"#####",
			"#####",
			"#####",
		), 30},
	})
}
func TestPart2(t *testing.T) {
	runTests(t, part2, []testCase{
		// one square each
		{"one a", grid(
			"#...#",
			".....",
			".....",
			".....",
			"#...#",
		), 1},
		{"one b", grid(
			".#...",
			"....#",
			".....",
			"#....",
			"...#.",
		), 1},
		{"one c", grid(
			"..#..",
			".....",
			"#...#",
			".....",
			"..#..",
		), 1},
		{"one d", grid(
			"....#..",
			".......",
			"#......",
			".......",
			"......#",
			".......",
			"..#....",
		), 1},

		// six squares each
		{"six a", grid(
			"#..#..#",
			".......",
			".......",
			"#..#..#",
			".......",
			".......",
			"#..#..#",
		), 6},
		{"six b", grid(
			"..#....",
			"....#..",
			".#....#",
			"...#...",
			"#....#.",
			"..#....",
			"....#..",
		), 6},

		// larger counts
		{"five", grid(
			"#.###",
			".##.#",
			"##.##",
			".#.#.",
			".##.#",
		), 5},
		{"full", grid(
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
			"#######",
		), 196},
	})
}