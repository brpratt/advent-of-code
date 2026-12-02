package main

import (
	"fmt"

	"github.com/brpratt/advent-of-code/file"
)

func part01(line string) int {
	floor := 0
	for _, c := range line {
		switch c {
		case '(':
			floor++
		case ')':
			floor--
		}
	}
	return floor
}

func part02(line string) int {
	floor, position := 0, 0
	for _, c := range line {
		position++
		switch c {
		case '(':
			floor++
		case ')':
			floor--
		}
		if floor < 0 {
			return position
		}
	}
	return -1
}

func main() {
	input := file.Must(file.ReadLines("input.txt"))[0]
	fmt.Println(part01(input))
	fmt.Println(part02(input))
}
