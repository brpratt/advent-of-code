package main

import (
	"os"
	"strings"
	"testing"

	"github.com/brpratt/advent-of-code/file"
)

func TestPart01(t *testing.T) {
	t.Run("example 1", func(t *testing.T) {
		input := `#...#
.....
.....
.....
#...#`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 2", func(t *testing.T) {
		input := `.#..#
.....
.....
.#..#
.....`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 3", func(t *testing.T) {
		input := `.....
.....
.##..
.##..
.....`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 4", func(t *testing.T) {
		input := `#.###
.##.#
##.##
.#.#.
.##.#`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 5", func(t *testing.T) {
		input := `#..#
.##.
.##.
#..#`

		grid := parseGrid(strings.NewReader(input))

		want := 2
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 6", func(t *testing.T) {
		input := `#...#
.....
..#.#
.....
#.#.#`

		grid := parseGrid(strings.NewReader(input))

		want := 2
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 7", func(t *testing.T) {
		input := `#...#..
.......
..#...#
.......
#...#..
.......
..#...#`

		grid := parseGrid(strings.NewReader(input))

		want := 2
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 8", func(t *testing.T) {
		input := `.##..
.##.#
.....
#.##.
..##.`

		grid := parseGrid(strings.NewReader(input))

		want := 2
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 9", func(t *testing.T) {
		input := `#.#.#
.....
#.#.#
.....
#.#.#`

		grid := parseGrid(strings.NewReader(input))

		want := 5
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 10", func(t *testing.T) {
		input := `#####
#####
#####
#####
#####`

		grid := parseGrid(strings.NewReader(input))

		want := 30
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("actual", func(t *testing.T) {
		input := file.Must(os.Open("input.txt"))
		defer input.Close()

		grid := parseGrid(input)

		want := 377
		got := part01(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})
}

func TestPart02(t *testing.T) {
	t.Run("example 1", func(t *testing.T) {
		input := `#...#
.....
.....
.....
#...#`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 2", func(t *testing.T) {
		input := `.#...
....#
.....
#....
...#.`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 3", func(t *testing.T) {
		input := `..#..
.....
#...#
.....
..#..`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 4", func(t *testing.T) {
		input := `....#..
.......
#......
.......
......#
.......
..#....`

		grid := parseGrid(strings.NewReader(input))

		want := 1
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 5", func(t *testing.T) {
		input := `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

		grid := parseGrid(strings.NewReader(input))

		want := 6
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 6", func(t *testing.T) {
		input := `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

		grid := parseGrid(strings.NewReader(input))

		want := 6
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 7", func(t *testing.T) {
		input := `#.###
.##.#
##.##
.#.#.
.##.#`

		grid := parseGrid(strings.NewReader(input))

		want := 5
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("example 8", func(t *testing.T) {
		input := `#######
#######
#######
#######
#######
#######
#######`

		grid := parseGrid(strings.NewReader(input))

		want := 196
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})

	t.Run("actual", func(t *testing.T) {
		input := file.Must(os.Open("input.txt"))
		defer input.Close()

		grid := parseGrid(input)

		want := 1773
		got := part02(grid)

		if got != want {
			t.Fatalf("want %d, got %d", want, got)
		}
	})
}
