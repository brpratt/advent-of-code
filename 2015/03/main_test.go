package main

import (
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		input  string
		p1, p2 int
	}{
		{">", 2, 2},
		{"^>v<", 4, 3},
		{"^v^v^v^v^v", 2, 11},
		{"^v", 2, 3},
		{"", 1, 1},
		{"^xv", 2, 2},
	} {
		if got := part01(test.input); got != test.p1 {
			t.Errorf("part01(%q) = %d, want %d", test.input, got, test.p1)
		}
		if got := part02(test.input); got != test.p2 {
			t.Errorf("part02(%q) = %d, want %d", test.input, got, test.p2)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := strings.TrimSpace(file.Must(file.ReadLines("input.txt"))[0])
	if got := part01(input); got != 2081 {
		t.Errorf("part01 = %d, want 2081", got)
	}
	if got := part02(input); got != 2341 {
		t.Errorf("part02 = %d, want 2341", got)
	}
}
