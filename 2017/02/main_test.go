package main

import (
	"os"
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	sheet := parseSheet(strings.NewReader("5 1 9 5\n7 5 3\n2 4 6 8\n"))
	if got := part01(sheet); got != 18 {
		t.Errorf("part01 = %d, want 18", got)
	}
	sheet = parseSheet(strings.NewReader("5 9 2 8\n9 4 7 3\n3 8 6 5\n"))
	if got := part02(sheet); got != 9 {
		t.Errorf("part02 = %d, want 9", got)
	}
}

func TestFirstDivisiblePair(t *testing.T) {
	sheet := parseSheet(strings.NewReader("8 2 4\n5 7\n"))
	if got := part02(sheet); got != 4 {
		t.Errorf("part02 = %d, want 4", got)
	}
}

func TestAnswers(t *testing.T) {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	sheet := parseSheet(input)
	if got := part01(sheet); got != 45972 {
		t.Errorf("part01 = %d, want 45972", got)
	}
	if got := part02(sheet); got != 326 {
		t.Errorf("part02 = %d, want 326", got)
	}
}
