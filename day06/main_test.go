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

func lines(input ...string) string { return strings.Join(input, "\n") }

var example = lines(
	"7-8",
	"6-9,8",
	"1-4,6",
	"5-7,6,2",
	"9-2,4",
	"3-1",
	"8-3",
)

var targets = map[string]coord{
	"1": {11, 20},
	"2": {10, 22},
	"3": {12, 20},
}

func TestParts(t *testing.T) {
	t.Run("part1", func(t *testing.T) {
		want := 6
		if got := part1(example); got != 6 {
			t.Errorf("got %d, want %d", got, want)
		}
	})
	t.Run("part2", func(t *testing.T) {
		want := coord{12, 22}
		if got := part2(example, targets, "7"); got != want {
			t.Errorf("got %d, want %v", got, want)
		}
	})
}
