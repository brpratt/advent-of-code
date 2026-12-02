package main

import (
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	for _, test := range []struct {
		input int
		want  int
	}{
		{1, 0},
		{2, 1},
		{3, 2},
		{4, 1},
		{5, 2},
		{9, 2},
		{12, 3},
		{23, 2},
		{25, 4},
		{1024, 31},
	} {
		if got := part01(test.input); got != test.want {
			t.Errorf("part01(%d) = %d, want %d", test.input, got, test.want)
		}
	}
	for _, test := range []struct {
		input int
		want  int
	}{
		{1, 1},
		{2, 2},
		{23, 23},
		{24, 25},
		{25, 25},
		{26, 26},
		{27, 54},
		{747, 747},
	} {
		if got := part02(test.input); got != test.want {
			t.Errorf("part02(%d) = %d, want %d", test.input, got, test.want)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := strings.TrimSpace(string(file.Must(os.ReadFile("input.txt"))))
	n := file.Must(strconv.Atoi(input))
	if got := part01(n); got != 419 {
		t.Errorf("part01 = %d, want 419", got)
	}
	if got := part02(n); got != 295229 {
		t.Errorf("part02 = %d, want 295229", got)
	}
}
