package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func parseSheet(r io.Reader) [][]int {
	var sheet [][]int
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) == 0 {
			panic("empty spreadsheet row")
		}
		row := make([]int, 0, len(fields))
		for _, field := range fields {
			n, err := strconv.Atoi(field)
			if err != nil {
				panic(fmt.Errorf("invalid spreadsheet value %q: %w", field, err))
			}
			row = append(row, n)
		}
		sheet = append(sheet, row)
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	return sheet
}

func part01(sheet [][]int) int {
	total := 0
	for _, row := range sheet {
		lowest, highest := row[0], row[0]
		for _, n := range row[1:] {
			lowest = min(lowest, n)
			highest = max(highest, n)
		}
		total += highest - lowest
	}
	return total
}

func part02(sheet [][]int) int {
	total := 0
	for _, row := range sheet {
		found := false
		for i := 0; i < len(row)-1 && !found; i++ {
			for j := i + 1; j < len(row); j++ {
				high, low := max(row[i], row[j]), min(row[i], row[j])
				if high%low == 0 {
					total += high / low
					found = true
					break
				}
			}
		}
	}
	return total
}

func main() {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	sheet := parseSheet(input)
	fmt.Println(part01(sheet))
	fmt.Println(part02(sheet))
}
