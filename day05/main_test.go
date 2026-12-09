package main

import (
	"testing"
)

type testCase struct {
	name  string
	input string
	want  int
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

func TestParts(t *testing.T) {
	runTests(t, part1, []testCase{
		{"part1", "[9] [*9] [/2] [1->9] [oct] [bksp]", 4268},
	})
	runTests(t, part2, []testCase{
		{"part2", "[9] [*9] [/2] [1->9] [oct] [bksp]", 35332647},
	})
}
