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
		{"ugknbfddgicrmopn", 1},
		{"aaa", 1},
		{"jchzalrnumimnmhp", 0},
		{"haegwjzuvuyypxyu", 0},
		{"dvszwmarrgswjxmb", 0},
		{"aeiéé", 1},
	} {
		if got := part01([]string{test.input}); got != test.want {
			t.Errorf("part01(%q) = %d, want %d", test.input, got, test.want)
		}
	}
	for _, test := range []struct {
		input string
		want  int
	}{
		{"aaa", 0},
		{"aaaa", 1},
		{"qjhvhtzxzqqjkmpb", 1},
		{"xxyxx", 1},
		{"uurcxstgmygtbstg", 0},
		{"ieodomkazucvgmuy", 0},
		{"éééé", 1},
	} {
		if got := part02([]string{test.input}); got != test.want {
			t.Errorf("part02(%q) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestAnswers(t *testing.T) {
	lines := file.Must(file.ReadLines("input.txt"))
	if got := part01(lines); got != 236 {
		t.Errorf("part01 = %d, want 236", got)
	}
	if got := part02(lines); got != 51 {
		t.Errorf("part02 = %d, want 51", got)
	}
}
