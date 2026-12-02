package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func parseBanks(input string) []int {
	fields := strings.Fields(input)
	if len(fields) == 0 {
		panic("no memory banks")
	}
	banks := make([]int, 0, len(fields))
	for _, field := range fields {
		n, err := strconv.Atoi(field)
		if err != nil || n < 0 {
			panic(fmt.Sprintf("invalid memory bank %q", field))
		}
		banks = append(banks, n)
	}
	return banks
}

func cycles(initial []int) (int, int) {
	banks := slices.Clone(initial)
	if len(banks) == 0 {
		panic("no memory banks")
	}
	seen := make(map[string]int)
	for count := 0; ; count++ {
		key := fmt.Sprint(banks)
		if first, ok := seen[key]; ok {
			return count, count - first
		}
		seen[key] = count
		maxIndex := 0
		for i := 1; i < len(banks); i++ {
			if banks[i] > banks[maxIndex] {
				maxIndex = i
			}
		}
		blocks := banks[maxIndex]
		banks[maxIndex] = 0
		for i := 1; i <= blocks; i++ {
			banks[(maxIndex+i)%len(banks)]++
		}
	}
}

func part01(banks []int) int {
	count, _ := cycles(banks)
	return count
}

func part02(banks []int) int {
	_, size := cycles(banks)
	return size
}

func main() {
	input := string(file.Must(os.ReadFile("input.txt")))
	banks := parseBanks(strings.SplitN(input, "\n", 2)[0])
	p1, p2 := cycles(banks)
	fmt.Println(p1)
	fmt.Println(p2)
}
