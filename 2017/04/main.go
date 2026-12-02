package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func parsePhrases(r io.Reader) []string {
	var phrases []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		phrases = append(phrases, scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return phrases
}

func valid(phrase string, anagrams bool) bool {
	seen := make(map[string]bool)
	for _, word := range strings.Fields(phrase) {
		key := word
		if anagrams {
			letters := []rune(word)
			slices.Sort(letters)
			key = string(letters)
		}
		if seen[key] {
			return false
		}
		seen[key] = true
	}
	return true
}

func countValid(phrases []string, anagrams bool) int {
	count := 0
	for _, phrase := range phrases {
		if valid(phrase, anagrams) {
			count++
		}
	}
	return count
}

func part01(phrases []string) int { return countValid(phrases, false) }
func part02(phrases []string) int { return countValid(phrases, true) }

func main() {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	phrases := parsePhrases(input)
	fmt.Println(part01(phrases))
	fmt.Println(part02(phrases))
}
