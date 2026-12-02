package main

import (
	"os"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		phrase string
		p1, p2 int
	}{
		{"aa bb cc dd ee", 1, 1},
		{"aa bb cc dd aa", 0, 0},
		{"aa bb cc dd aaa", 1, 1},
		{"abcde xyz ecdab", 1, 0},
		{"a ab abc abd abf abj", 1, 1},
		{"iiii oiii ooii oooi oooo", 1, 1},
		{"oiii ioii iioi iiio", 1, 0},
		{"éa aé", 1, 0},
		{"", 1, 1},
	} {
		phrases := []string{test.phrase}
		if got := part01(phrases); got != test.p1 {
			t.Errorf("part01(%q) = %d, want %d", test.phrase, got, test.p1)
		}
		if got := part02(phrases); got != test.p2 {
			t.Errorf("part02(%q) = %d, want %d", test.phrase, got, test.p2)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	phrases := parsePhrases(input)
	if got := part01(phrases); got != 383 {
		t.Errorf("part01 = %d, want 383", got)
	}
	if got := part02(phrases); got != 265 {
		t.Errorf("part02 = %d, want 265", got)
	}
}
