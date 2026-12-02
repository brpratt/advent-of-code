package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

type point struct{ x, y int }

type instruction struct {
	action      string
	start, stop point
}

func parsePoint(raw string) point {
	fields := strings.Split(raw, ",")
	if len(fields) != 2 {
		panic(fmt.Sprintf("invalid point: %q", raw))
	}
	x, err := strconv.Atoi(fields[0])
	if err != nil {
		panic(fmt.Errorf("invalid point %q: %w", raw, err))
	}
	y, err := strconv.Atoi(fields[1])
	if err != nil {
		panic(fmt.Errorf("invalid point %q: %w", raw, err))
	}
	if x < 0 || x >= 1000 || y < 0 || y >= 1000 {
		panic(fmt.Sprintf("point outside grid: %q", raw))
	}
	return point{x, y}
}

func parseInstructions(lines []string) []instruction {
	instructions := make([]instruction, 0, len(lines))
	for _, line := range lines {
		fields := strings.Fields(line)
		action := ""
		if len(fields) == 5 && fields[0] == "turn" && (fields[1] == "on" || fields[1] == "off") {
			action = fields[1]
			fields = fields[2:]
		} else if len(fields) == 4 && fields[0] == "toggle" {
			action = "toggle"
			fields = fields[1:]
		} else {
			panic(fmt.Sprintf("invalid instruction: %q", line))
		}
		if fields[1] != "through" {
			panic(fmt.Sprintf("invalid instruction: %q", line))
		}
		instructions = append(instructions, instruction{action, parsePoint(fields[0]), parsePoint(fields[2])})
	}
	return instructions
}

func brightness(instructions []instruction, variable bool) int {
	lights := make([]int, 1000*1000)
	for _, instruction := range instructions {
		for y := instruction.start.y; y <= instruction.stop.y; y++ {
			for x := instruction.start.x; x <= instruction.stop.x; x++ {
				light := &lights[y*1000+x]
				switch instruction.action {
				case "on":
					if variable {
						*light++
					} else {
						*light = 1
					}
				case "off":
					if variable && *light > 0 {
						*light--
					} else if !variable {
						*light = 0
					}
				case "toggle":
					if variable {
						*light += 2
					} else {
						*light = 1 - *light
					}
				}
			}
		}
	}
	total := 0
	for _, light := range lights {
		total += light
	}
	return total
}

func part01(instructions []instruction) int { return brightness(instructions, false) }
func part02(instructions []instruction) int { return brightness(instructions, true) }

func main() {
	instructions := parseInstructions(file.Must(file.ReadLines("input.txt")))
	fmt.Println(part01(instructions))
	fmt.Println(part02(instructions))
}
