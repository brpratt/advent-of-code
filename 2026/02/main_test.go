package main

import (
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestPart01(t *testing.T) {
	t.Run("example", func(t *testing.T) {
		tests := []struct {
			program string
			want    int
		}{
			{"obbvb", 16},
			{"roygbv", 11},
			{"vbgyor", 30},
			{"vvvvvv", 35},
		}

		for i, test := range tests {
			got := part01(test.program)

			if test.want != got {
				t.Errorf("[test %d] want %d, got %d", i, test.want, got)
			}
		}
	})

	t.Run("actual", func(t *testing.T) {
		input := file.Must(file.ReadLines("input.txt"))

		want := 3270
		got := part01(input[0])

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})
}

func TestPart02(t *testing.T) {
	t.Run("example", func(t *testing.T) {
		tests := []struct {
			program string
			want    int
		}{
			{"rybryb", 32},
			{"vrvbvg", 33},
			{"groovyyoyo", 55},
			{"roygbvroygbvroygbv", 103},
		}

		for i, test := range tests {
			got := part02(test.program)

			if test.want != got {
				t.Errorf("[test %d] want %d, got %d", i, test.want, got)
			}
		}
	})

	t.Run("actual", func(t *testing.T) {
		input := file.Must(file.ReadLines("input.txt"))

		want := 5431
		got := part02(input[0])

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})
}
