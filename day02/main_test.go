package main

import (
	"testing"
)

type testCase struct {
	input string
	want  int
}

func runTests(t *testing.T, fn func(string) int, tests []testCase) {
	t.Helper()

	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			if got := fn(test.input); got != test.want {
				t.Errorf("got = %d, want %d", got, test.want)
			}
		})
	}
}

func TestPart1(t *testing.T) {
	runTests(t, part1, []testCase{
		{"obbvb", 16},
		{"roygbv", 11},
		{"vbgyor", 30},
		{"vvvvvv", 35},
	})
}

func TestPart2(t *testing.T) {
	runTests(t, part2, []testCase{
		{"rybryb", 32},
		{"vrvbvg", 33},
		{"groovyyoyo", 55},
		{"roygbvroygbvroygbv", 103},
	})
}
