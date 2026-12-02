package main

import (
	"fmt"

	"github.com/brpratt/advent-of-code/file"
)

const waypoints = "roygbv"

type robot struct {
	pos   int
	steps int
}

func (r *robot) next(waypoint byte) {
	r.steps++
	r.pos++

	if r.pos >= len(waypoints) {
		r.pos = 0
	}

	for waypoints[r.pos] != waypoint {
		r.steps++
		r.pos++

		if r.pos >= len(waypoints) {
			r.pos = 0
		}
	}
}

func part01(program string) int {
	var r robot

	for i := 0; i < len(program); i++ {
		r.next(program[i])
	}

	return r.steps
}

func hist(program string) map[byte]int {
	h := make(map[byte]int)

	for i := 0; i < len(program); i++ {
		waypoint := program[i]
		h[waypoint]++
	}

	return h
}

func part02(program string) int {
	var r robot
	h := hist(program)

	for i := 0; i < len(program); i++ {
		furthest := r.pos

		for h[waypoints[furthest]] == 0 {
			furthest--
			if furthest < 0 {
				furthest = len(waypoints) - 1
			}
		}

		waypoint := waypoints[furthest]
		r.next(waypoint)
		h[waypoint]--
	}

	return r.steps
}

func main() {
	input := file.Must(file.ReadLines("input.txt"))

	fmt.Println(part01(input[0]))
	fmt.Println(part02(input[0]))
}
