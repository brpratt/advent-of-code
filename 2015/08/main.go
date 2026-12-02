package main

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/brpratt/advent-of-code/file"
)

func memoryLength(line string) int {
	if len(line) < 2 || line[0] != '"' || line[len(line)-1] != '"' {
		panic(fmt.Sprintf("invalid string literal: %q", line))
	}
	remaining := line[1 : len(line)-1]
	length := 0
	for len(remaining) > 0 {
		_, _, rest, err := strconv.UnquoteChar(remaining, '"')
		if err != nil {
			panic(fmt.Errorf("invalid string literal %q: %w", line, err))
		}
		length++
		remaining = rest
	}
	return length
}

func part01(lines []string) int {
	diff := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			diff += utf8.RuneCountInString(line) - memoryLength(line)
		}
	}
	return diff
}

func part02(lines []string) int {
	diff := 0
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			diff += 2 + strings.Count(line, `"`) + strings.Count(line, `\`)
		}
	}
	return diff
}

func main() {
	lines := file.Must(file.ReadLines("input.txt"))
	fmt.Println(part01(lines))
	fmt.Println(part02(lines))
}
