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
		{"0\n3\n0\n1\n-3\n", 5, 10},
		{"-1\n", 4, 4},
		{"1\n-1\n", 3, 3},
	} {
		instructions := parseInstructions(strings.NewReader(test.input))
		original := append([]int(nil), instructions...)
		if got := part01(instructions); got != test.p1 {
			t.Errorf("part01(%q) = %d, want %d", test.input, got, test.p1)
		}
		if got := part02(instructions); got != test.p2 {
			t.Errorf("part02(%q) = %d, want %d", test.input, got, test.p2)
		}
		if !reflect.DeepEqual(instructions, original) {
			t.Errorf("instructions changed: got %v, want %v", instructions, original)
		}
	}
}

func TestAnswers(t *testing.T) {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	instructions := parseInstructions(input)
	if got := part01(instructions); got != 336905 {
		t.Errorf("part01 = %d, want 336905", got)
	}
	if got := part02(instructions); got != 21985262 {
		t.Errorf("part02 = %d, want 21985262", got)
	}
}
