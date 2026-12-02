package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

type box [3]int

func parseBoxes(lines []string) []box {
	boxes := make([]box, 0, len(lines))
	for _, line := range lines {
		fields := strings.Split(strings.TrimSpace(line), "x")
		if len(fields) != 3 {
			panic(fmt.Sprintf("invalid dimensions: %q", line))
		}
		var b box
		for i, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				panic(fmt.Errorf("invalid dimensions %q: %w", line, err))
			}
			b[i] = n
		}
		sort.Ints(b[:])
		boxes = append(boxes, b)
	}
	return boxes
}

func part01(boxes []box) int {
	total := 0
	for _, b := range boxes {
		l, w, h := b[0], b[1], b[2]
		total += 3*l*w + 2*w*h + 2*h*l
	}
	return total
}

func part02(boxes []box) int {
	total := 0
	for _, b := range boxes {
		total += 2*(b[0]+b[1]) + b[0]*b[1]*b[2]
	}
	return total
}

func main() {
	boxes := parseBoxes(file.Must(file.ReadLines("input.txt")))
	fmt.Println(part01(boxes))
	fmt.Println(part02(boxes))
}
