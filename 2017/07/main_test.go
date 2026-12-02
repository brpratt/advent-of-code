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
		want  string
	}{
		{"single (4)\n", "single"},
		{"leaf (3)\nroot (1) -> branch, leaf\nbranch (2) -> twig\ntwig (5)\n", "root"},
		{"root (1) -> branch, leaf\nbranch (2) -> twig\ntwig (5)\nleaf (3)\n", "root"},
	} {
		if got := bottomNode(strings.NewReader(test.input)); got != test.want {
			t.Errorf("bottomNode(%q) = %q, want %q", test.input, got, test.want)
		}
	}
}

func TestAnswer(t *testing.T) {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	if got := bottomNode(input); got != "ahnofa" {
		t.Errorf("bottomNode = %q, want ahnofa", got)
	}
}
