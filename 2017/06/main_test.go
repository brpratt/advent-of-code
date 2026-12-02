package main

import (
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		input  string
		p1, p2 int
	}{
		{"0 2 7 0", 5, 4},
		{"1 1", 2, 2},
		{"0", 1, 1},
	} {
		banks := parseBanks(test.input)
		original := append([]int(nil), banks...)
		if got := part01(banks); got != test.p1 {
			t.Errorf("part01(%q) = %d, want %d", test.input, got, test.p1)
		}
		if got := part02(banks); got != test.p2 {
			t.Errorf("part02(%q) = %d, want %d", test.input, got, test.p2)
		}
		if !reflect.DeepEqual(banks, original) {
			t.Errorf("banks changed: got %v, want %v", banks, original)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := strings.TrimSpace(string(file.Must(os.ReadFile("input.txt"))))
	banks := parseBanks(input)
	if got := part01(banks); got != 6681 {
		t.Errorf("part01 = %d, want 6681", got)
	}
	if got := part02(banks); got != 2392 {
		t.Errorf("part02 = %d, want 2392", got)
	}
}
