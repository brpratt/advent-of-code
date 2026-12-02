package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

type point struct{ x, y int }

func move(p point, direction rune) point {
	switch direction {
	case '<':
		p.x--
	case '>':
		p.x++
	case '^':
		p.y++
	case 'v':
		p.y--
	}
	return p
}

func visited(line string, deliverers int) int {
	positions := make([]point, deliverers)
	houses := map[point]bool{{}: true}
	turn := 0
	for _, direction := range line {
		positions[turn] = move(positions[turn], direction)
		houses[positions[turn]] = true
		turn = (turn + 1) % deliverers
	}
	return len(houses)
}

func part01(line string) int { return visited(line, 1) }
func part02(line string) int { return visited(line, 2) }

func main() {
	input := strings.TrimSpace(strings.SplitN(string(file.Must(os.ReadFile("input.txt"))), "\n", 2)[0])
	fmt.Println(part01(input))
	fmt.Println(part02(input))
}
