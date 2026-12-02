package main

import (
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	lines := strings.Split(`""
"abc"
"aaa\"aaa"
"\x27"`, "\n")
	if got := part01(lines); got != 12 {
		t.Errorf("part01 = %d, want 12", got)
	}
	if got := part02(lines); got != 19 {
		t.Errorf("part02 = %d, want 19", got)
	}
}

func TestHexAndUnicode(t *testing.T) {
	lines := []string{`"\xa8é"`, "", `"\\"`}
	if got := part01(lines); got != 8 {
		t.Errorf("part01 = %d, want 8", got)
	}
	if got := part02(lines); got != 11 {
		t.Errorf("part02 = %d, want 11", got)
	}
}

func TestAnswers(t *testing.T) {
	lines := file.Must(file.ReadLines("input.txt"))
	if got := part01(lines); got != 1371 {
		t.Errorf("part01 = %d, want 1371", got)
	}
	if got := part02(lines); got != 2117 {
		t.Errorf("part02 = %d, want 2117", got)
	}
}
