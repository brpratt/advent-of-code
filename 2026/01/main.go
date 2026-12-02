package main

import (
	"fmt"
	"slices"

	"github.com/brpratt/advent-of-code/file"
)

type item struct {
	id    int
	count int
}

func hist(nums []int) map[int]int {
	h := make(map[int]int)

	for _, num := range nums {
		h[num]++
	}

	return h
}

func itemize(hist map[int]int) []item {
	items := make([]item, 0)

	for id, count := range hist {
		items = append(items, item{id: id, count: count})
	}

	slices.SortFunc(items, func(a, b item) int {
		if a.count < b.count {
			return -1
		}
		if a.count > b.count {
			return 1
		}
		return 0
	})

	return items
}

func part01(ids []int) int {
	items := itemize(hist(ids))
	nitems := len(items)

	return items[nitems-1].id * items[nitems-2].id * items[nitems-3].id
}

func part02(ids []int) int {
	items := itemize(hist(ids))

	return items[0].id * items[1].id * items[2].id
}

func main() {
	input := file.Must(file.ReadNumbers("input.txt"))

	fmt.Println(part01(input))
	fmt.Println(part02(input))
}
