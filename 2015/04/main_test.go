package main

import (
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		key  string
		want int
	}{
		{"abcdef", 609043},
		{"pqrstuv", 1048970},
	} {
		if got := part01(test.key); got != test.want {
			t.Errorf("part01(%q) = %d, want %d", test.key, got, test.want)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := strings.TrimSpace(file.Must(file.ReadLines("input.txt"))[0])
	if got := part01(input); got != 282749 {
		t.Errorf("part01 = %d, want 282749", got)
	}
	if got := part02(input); got != 9962624 {
		t.Errorf("part02 = %d, want 9962624", got)
	}
}
