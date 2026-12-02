package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func parseDigits(input string) []int {
	digits := make([]int, 0, len(input))
	for _, c := range input {
		if c < '0' || c > '9' {
			panic(fmt.Sprintf("invalid captcha digit %q", c))
		}
		digits = append(digits, int(c-'0'))
	}
	if len(digits) == 0 {
		panic("empty captcha")
	}
	return digits
}

func captcha(digits []int, offset int) int {
	sum := 0
	for i, digit := range digits {
		if digit == digits[(i+offset)%len(digits)] {
			sum += digit
		}
	}
	return sum
}

func part01(digits []int) int { return captcha(digits, 1) }
func part02(digits []int) int { return captcha(digits, len(digits)/2) }

func main() {
	input := string(file.Must(os.ReadFile("input.txt")))
	digits := parseDigits(strings.TrimSpace(strings.SplitN(input, "\n", 2)[0]))
	fmt.Println(part01(digits))
	fmt.Println(part02(digits))
}
