package main

import (
	"strings"
	"testing"
)

func lines(input ...string) string { return strings.Join(input, "\n") }

var example = lines(
"Seed: abcde",
"Password start: 60",
"Password length: 8",
)

func TestParts(t *testing.T) {
	t.Run("part1", func(t *testing.T) {
		want := "dceacbed"
		if got := part1(example); got != want {
			t.Errorf("got %v, want %v", got, want)
		}
	})
}
