package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func parseInstructions(r io.Reader) []int {
	var instructions []int
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		n, err := strconv.Atoi(line)
		if err != nil {
			panic(fmt.Errorf("invalid instruction %q: %w", line, err))
		}
		instructions = append(instructions, n)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return instructions
}

func countSteps(instructions []int, strange bool) int {
	jumps := slices.Clone(instructions)
	index, steps := 0, 0
	for {
		// The original Python implementation permits negative list indices.
		current := index
		if current < 0 {
			current += len(jumps)
		}
		if current < 0 || current >= len(jumps) {
			panic(fmt.Sprintf("instruction index out of range: %d", index))
		}
		offset := jumps[current]
		next := index + offset
		steps++
		if next >= len(jumps) {
			return steps
		}
		if strange && offset >= 3 {
			jumps[current]--
		} else {
			jumps[current]++
		}
		index = next
	}
}

func part01(instructions []int) int { return countSteps(instructions, false) }
func part02(instructions []int) int { return countSteps(instructions, true) }

func main() {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	instructions := parseInstructions(input)
	fmt.Println(part01(instructions))
	fmt.Println(part02(instructions))
}
