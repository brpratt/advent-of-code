package main

import (
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		lines         []string
		paper, ribbon int
	}{
		{[]string{"2x3x4"}, 58, 34},
		{[]string{"1x1x10"}, 43, 14},
		{[]string{"2x3x4", "1x1x10"}, 101, 48},
		{[]string{"4x2x3"}, 58, 34},
	} {
		boxes := parseBoxes(test.lines)
		if got := part01(boxes); got != test.paper {
			t.Errorf("part01(%v) = %d, want %d", test.lines, got, test.paper)
		}
		if got := part02(boxes); got != test.ribbon {
			t.Errorf("part02(%v) = %d, want %d", test.lines, got, test.ribbon)
		}
	}
}

func TestAnswers(t *testing.T) {
	boxes := parseBoxes(file.Must(file.ReadLines("input.txt")))
	if got := part01(boxes); got != 1586300 {
		t.Errorf("part01 = %d, want 1586300", got)
	}
	if got := part02(boxes); got != 3737498 {
		t.Errorf("part02 = %d, want 3737498", got)
	}
}
