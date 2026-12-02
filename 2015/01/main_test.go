package main

import (
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		input string
		want  int
	}{
		{"(())", 0},
		{"()()", 0},
		{"(((", 3},
		{"(()(()(", 3},
		{"))(((((", 3},
		{"())", -1},
		{"))(", -1},
		{")))", -3},
		{")())())", -3},
	} {
		if got := part01(test.input); got != test.want {
			t.Errorf("part01(%q) = %d, want %d", test.input, got, test.want)
		}
	}
	for _, test := range []struct {
		input string
		want  int
	}{
		{")", 1},
		{"()())", 5},
		{"()", -1},
		{"é)", 2},
	} {
		if got := part02(test.input); got != test.want {
			t.Errorf("part02(%q) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := file.Must(file.ReadLines("input.txt"))[0]
	if got := part01(input); got != 74 {
		t.Errorf("part01 = %d, want 74", got)
	}
	if got := part02(input); got != 1795 {
		t.Errorf("part02 = %d, want 1795", got)
	}
}
