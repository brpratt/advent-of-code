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

func bottomNode(r io.Reader) string {
	nodes := make(map[string]bool)
	children := make(map[string]bool)
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		fields := strings.Fields(scanner.Text())
		if len(fields) < 2 || !strings.HasPrefix(fields[1], "(") || !strings.HasSuffix(fields[1], ")") {
			panic(fmt.Sprintf("invalid program: %q", scanner.Text()))
		}
		if _, err := strconv.Atoi(fields[1][1 : len(fields[1])-1]); err != nil {
			panic(fmt.Errorf("invalid program weight %q: %w", fields[1], err))
		}
		if nodes[fields[0]] {
			panic(fmt.Sprintf("duplicate program %q", fields[0]))
		}
		nodes[fields[0]] = true
		if len(fields) > 2 {
			if len(fields) < 4 || fields[2] != "->" {
				panic(fmt.Sprintf("invalid program: %q", scanner.Text()))
			}
			for _, child := range fields[3:] {
				children[strings.TrimSuffix(child, ",")] = true
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}
	for child := range children {
		if !nodes[child] {
			panic(fmt.Sprintf("undefined program %q", child))
		}
	}
	root := ""
	for name := range nodes {
		if !children[name] {
			if root != "" {
				panic("multiple bottom programs")
			}
			root = name
		}
	}
	if root == "" {
		panic("no bottom program")
	}
	return root
}

func main() {
	input := file.Must(os.Open("input.txt"))
	defer input.Close()
	fmt.Println(bottomNode(input))
}
