package main

import (
	"os"
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		input string
		want  int
	}{
		{"1122", 3},
		{"1111", 4},
		{"1234", 0},
		{"91212129", 9},
		{"7", 7},
	} {
		if got := part01(parseDigits(test.input)); got != test.want {
			t.Errorf("part01(%q) = %d, want %d", test.input, got, test.want)
		}
	}
	for _, test := range []struct {
		input string
		want  int
	}{
		{"1212", 6},
		{"1221", 0},
		{"123425", 4},
		{"123123", 12},
		{"12131415", 4},
	} {
		if got := part02(parseDigits(test.input)); got != test.want {
			t.Errorf("part02(%q) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestAnswers(t *testing.T) {
	digits := parseDigits(strings.TrimSpace(string(file.Must(os.ReadFile("input.txt")))))
	if got := part01(digits); got != 1253 {
		t.Errorf("part01 = %d, want 1253", got)
	}
	if got := part02(digits); got != 1278 {
		t.Errorf("part02 = %d, want 1278", got)
	}
}
