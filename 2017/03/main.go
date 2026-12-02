package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

type point struct{ x, y int }

func part01(n int) int {
	if n < 1 {
		panic("spiral address must be positive")
	}
	radius := 0
	for (2*radius+1)*(2*radius+1) < n {
		radius++
	}
	if radius == 0 {
		return 0
	}
	edge := 2 * radius
	offset := ((2*radius+1)*(2*radius+1) - n) % edge
	return radius + abs(offset-radius)
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func part02(target int) int {
	if target < 1 {
		panic("spiral target must be positive")
	}
	values := map[point]int{{}: 1}
	if target == 1 {
		return 1
	}
	directions := []point{{1, 0}, {0, 1}, {-1, 0}, {0, -1}}
	pos := point{}
	for length, direction := 1, 0; ; length++ {
		for range 2 {
			delta := directions[direction%len(directions)]
			direction++
			for range length {
				pos.x += delta.x
				pos.y += delta.y
				sum := 0
				for y := -1; y <= 1; y++ {
					for x := -1; x <= 1; x++ {
						if x != 0 || y != 0 {
							sum += values[point{pos.x + x, pos.y + y}]
						}
					}
				}
				if sum >= target {
					return sum
				}
				values[pos] = sum
			}
		}
	}
}

func main() {
	input := strings.TrimSpace(string(file.Must(os.ReadFile("input.txt"))))
	n := file.Must(strconv.Atoi(input))
	fmt.Println(part01(n))
	fmt.Println(part02(n))
}
