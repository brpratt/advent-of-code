package main

import (
	"fmt"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func nice01(line string) bool {
	vowels, repeated := 0, false
	var previous rune
	for i, c := range line {
		if strings.ContainsRune("aeiou", c) {
			vowels++
		}
		if i > 0 && previous == c {
			repeated = true
		}
		previous = c
	}
	for _, pair := range []string{"ab", "cd", "pq", "xy"} {
		if strings.Contains(line, pair) {
			return false
		}
	}
	return vowels >= 3 && repeated
}

func nice02(line string) bool {
	chars := []rune(line)
	first := make(map[[2]rune]int)
	repeated, sandwich := false, false
	for i := 0; i < len(chars); i++ {
		if i >= 2 && chars[i] == chars[i-2] {
			sandwich = true
		}
		if i+1 < len(chars) {
			pair := [2]rune{chars[i], chars[i+1]}
			if start, ok := first[pair]; ok {
				if i-start >= 2 {
					repeated = true
				}
			} else {
				first[pair] = i
			}
		}
	}
	return repeated && sandwich
}

func part01(lines []string) int {
	count := 0
	for _, line := range lines {
		if nice01(line) {
			count++
		}
	}
	return count
}

func part02(lines []string) int {
	count := 0
	for _, line := range lines {
		if nice02(line) {
			count++
		}
	}
	return count
}

func main() {
	lines := file.Must(file.ReadLines("input.txt"))
	fmt.Println(part01(lines))
	fmt.Println(part02(lines))
}
