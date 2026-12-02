package main

import (
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestExamples(t *testing.T) {
	circuit := parseCircuit(strings.Split(`123 -> x
456 -> y
x AND y -> d
x OR y -> e
x LSHIFT 2 -> f
y RSHIFT 2 -> g
NOT x -> h
NOT y -> i
1 AND x -> j`, "\n"))
	for _, test := range []struct {
		wire string
		want int
	}{
		{"d", 72},
		{"e", 507},
		{"f", 492},
		{"g", 114},
		{"h", 65412},
		{"i", 65079},
		{"x", 123},
		{"y", 456},
		{"j", 1},
	} {
		if got := part01(circuit, test.wire); got != test.want {
			t.Errorf("signal(%q) = %d, want %d", test.wire, got, test.want)
		}
	}
}

func TestOverride(t *testing.T) {
	circuit := parseCircuit([]string{"123 -> b", "b LSHIFT 1 -> a"})
	if got := part01(circuit, "a"); got != 246 {
		t.Errorf("part01 = %d, want 246", got)
	}
	if got := part02(circuit, "a"); got != 26594 {
		t.Errorf("part02 = %d, want 26594", got)
	}
}

func TestAnswers(t *testing.T) {
	circuit := parseCircuit(file.Must(file.ReadLines("input.txt")))
	if got := part01(circuit, "a"); got != 46065 {
		t.Errorf("part01 = %d, want 46065", got)
	}
	if got := part02(circuit, "a"); got != 14134 {
		t.Errorf("part02 = %d, want 14134", got)
	}
}
