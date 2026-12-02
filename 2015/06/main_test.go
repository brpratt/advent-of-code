package main

import (
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		lines  []string
		p1, p2 int
	}{
		{[]string{"turn on 0,0 through 999,999"}, 1000000, 1000000},
		{[]string{"turn on 0,0 through 999,999", "toggle 0,0 through 999,0"}, 999000, 1002000},
		{[]string{"turn on 0,0 through 999,999", "turn off 499,499 through 500,500"}, 999996, 999996},
		{[]string{"turn on 0,0 through 0,0", "turn on 0,0 through 0,0"}, 1, 2},
		{[]string{"toggle 0,0 through 0,0", "turn off 0,0 through 0,0"}, 0, 1},
		{[]string{"turn off 0,0 through 0,0"}, 0, 0},
	} {
		instructions := parseInstructions(test.lines)
		if got := part01(instructions); got != test.p1 {
			t.Errorf("part01(%v) = %d, want %d", test.lines, got, test.p1)
		}
		if got := part02(instructions); got != test.p2 {
			t.Errorf("part02(%v) = %d, want %d", test.lines, got, test.p2)
		}
	}
}

func TestAnswers(t *testing.T) {
	instructions := parseInstructions(file.Must(file.ReadLines("input.txt")))
	if got := part01(instructions); got != 400410 {
		t.Errorf("part01 = %d, want 400410", got)
	}
	if got := part02(instructions); got != 15343601 {
		t.Errorf("part02 = %d, want 15343601", got)
	}
}
