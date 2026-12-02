package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

type connection struct {
	op, in1, in2 string
}

type circuit map[string]connection

func parseCircuit(lines []string) circuit {
	connections := make(circuit)
	for _, line := range lines {
		fields := strings.Fields(line)
		var out string
		var c connection
		switch {
		case len(fields) == 3 && fields[1] == "->":
			c, out = connection{"SET", fields[0], ""}, fields[2]
		case len(fields) == 4 && fields[0] == "NOT" && fields[2] == "->":
			c, out = connection{"NOT", fields[1], ""}, fields[3]
		case len(fields) == 5 && fields[3] == "->":
			switch fields[1] {
			case "AND", "OR", "LSHIFT", "RSHIFT":
				c, out = connection{fields[1], fields[0], fields[2]}, fields[4]
			default:
				panic(fmt.Sprintf("invalid instruction: %q", line))
			}
		default:
			panic(fmt.Sprintf("invalid instruction: %q", line))
		}
		connections[out] = c
	}
	return connections
}

func (c circuit) signal(wire string, signals map[string]int, visiting map[string]bool) int {
	if n, err := strconv.Atoi(wire); err == nil {
		return n
	}
	if n, ok := signals[wire]; ok {
		return n
	}
	if visiting[wire] {
		panic(fmt.Sprintf("cycle involving wire %q", wire))
	}
	connection, ok := c[wire]
	if !ok {
		panic(fmt.Sprintf("unknown wire %q", wire))
	}
	visiting[wire] = true
	a := c.signal(connection.in1, signals, visiting)
	value := 0
	switch connection.op {
	case "SET":
		value = a
	case "NOT":
		value = ^a & 0xffff
	case "AND":
		value = a & c.signal(connection.in2, signals, visiting) & 0xffff
	case "OR":
		value = (a | c.signal(connection.in2, signals, visiting)) & 0xffff
	case "LSHIFT", "RSHIFT":
		shift, err := strconv.Atoi(connection.in2)
		if err != nil || shift < 0 {
			panic(fmt.Sprintf("invalid shift %q", connection.in2))
		}
		if connection.op == "LSHIFT" {
			value = (a << shift) & 0xffff
		} else {
			value = (a >> shift) & 0xffff
		}
	}
	delete(visiting, wire)
	signals[wire] = value
	return value
}

func part01(c circuit, wire string) int {
	return c.signal(wire, make(map[string]int), make(map[string]bool))
}

func part02(c circuit, wire string) int {
	return c.signal(wire, map[string]int{"b": 46065}, make(map[string]bool))
}

func main() {
	circuit := parseCircuit(file.Must(file.ReadLines("input.txt")))
	fmt.Println(part01(circuit, "a"))
	fmt.Println(part02(circuit, "a"))
}
