package main

import (
	_ "embed"
	"testing"
)

//go:embed example.txt
var example string

func TestParts(t *testing.T) {
	tests := []struct {
		name string
		fn   func(string) int
		want int
	}{
		{"part1", part1, 186276},
		{"part2", part2, 193050},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := test.fn(example); got != test.want {
				t.Errorf("%s() = %d, want %d", test.name, got, test.want)
			}
		})
	}
}
