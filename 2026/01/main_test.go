package main

import (
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestPart01(t *testing.T) {
	t.Run("example", func(t *testing.T) {
		ids := []int{
			57,
			57,
			55,
			57,
			76,
			78,
			57,
			45,
			43,
			78,
			43,
			76,
			43,
			78,
			57,
			45,
			57,
			76,
			43,
			43,
			76,
		}

		expected := 186276
		got := part01(ids)

		if got != expected {
			t.Fatalf("expected %d, got %d", expected, got)
		}
	})

	t.Run("actual", func(t *testing.T) {
		input := file.Must(file.ReadNumbers("input.txt"))

		expected := 329571312
		got := part01(input)

		if got != expected {
			t.Fatalf("expected %d, got %d", expected, got)
		}
	})
}

func TestPart02(t *testing.T) {
	t.Run("example", func(t *testing.T) {
		ids := []int{
			57,
			57,
			55,
			57,
			76,
			78,
			57,
			45,
			43,
			78,
			43,
			76,
			43,
			78,
			57,
			45,
			57,
			76,
			43,
			43,
			76,
		}

		expected := 193050
		got := part02(ids)

		if got != expected {
			t.Fatalf("expected %d, got %d", expected, got)
		}
	})

	t.Run("actual", func(t *testing.T) {
		input := file.Must(file.ReadNumbers("input.txt"))

		expected := 158870400
		got := part02(input)

		if got != expected {
			t.Fatalf("expected %d, got %d", expected, got)
		}
	})
}
