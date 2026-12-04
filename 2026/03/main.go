package main

import (
	"bufio"
	"fmt"
	"io"
	"os"

	"github.com/brpratt/advent-of-code/file"
	"github.com/brpratt/advent-of-code/grid"
)

func parseGrid(r io.Reader) grid.Grid[bool] {
	var grid grid.Grid[bool]

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := scanner.Text()
		row := make([]bool, len(line))

		for i := 0; i < len(line); i++ {
			row[i] = line[i] == '#'
		}

		grid = append(grid, row)
	}

	return grid
}

// 0   1
// +---+
// |   |
// +---+
// 3   2
func corners(p grid.Point, n int) []grid.Point {
	if n < 1 {
		panic("square length less than 1")
	}

	corners := make([]grid.Point, 4)

	corners[0] = p
	corners[1] = grid.Point{X: p.X + n, Y: p.Y}
	corners[2] = grid.Point{X: p.X + n, Y: p.Y + n}
	corners[3] = grid.Point{X: p.X, Y: p.Y + n}

	return corners
}

func rotate(corners []grid.Point) {
	corners[1].Y += 1
	corners[2].Y += 1
	corners[2].X -= 1
	corners[3].X -= 1
}

func isSquare(g grid.Grid[bool], corners []grid.Point) (bool, bool) {
	for _, corner := range corners {
		isTree, inBound := g.Value(corner)
		if !inBound {
			return false, false
		}

		if !isTree {
			return false, true
		}
	}

	return true, true
}

func countSquares(g grid.Grid[bool], rotation bool) int {
	nsquares := 0

	for y := 0; y < len(g); y++ {
		for x := 0; x < len(g[y]); x++ {
			if !g[y][x] {
				continue
			}

			for n := 1; ; n++ {
				corners := corners(grid.Point{X: x, Y: y}, n)

				ok, inBound := isSquare(g, corners)
				if !inBound {
					break
				}

				if ok {
					nsquares++
				}

				if !rotation {
					continue
				}

				for {
					rotate(corners)

					ok, inBound = isSquare(g, corners)
					if !inBound {
						break
					}

					if ok {
						nsquares++
					}
				}
			}
		}
	}

	return nsquares
}

func part01(g grid.Grid[bool]) int {
	return countSquares(g, false)
}

func part02(g grid.Grid[bool]) int {
	return countSquares(g, true)
}

func main() {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()

	grid := parseGrid(input)

	fmt.Println(part01(grid))
	fmt.Println(part02(grid))
}
