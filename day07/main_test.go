package main

import (
	"strings"
	"testing"
)

func lines(input ...string) string { return strings.Join(input, "\n") }

var example = lines(
	"A is at 10606,13707",
	"B is +17,-161 from A",
	"C is -91,+60 from D",
	"E is at 10379,13888",
	"G is +0,-0 from H",
	"SHOVEL is between F and C",
	"F is at 9960,13817",
	"D is between E and B",
)

func TestParts(t *testing.T) {
	t.Run("part1", func(t *testing.T) {
		want := coord{10185, 13797}
		if got := part1(example); got != want {
			t.Errorf("got %d, want %d", got, want)
		}
	})
}
