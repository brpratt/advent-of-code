package main

import (
	"crypto/md5"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/brpratt/advent-of-code/file"
)

func mine(key string, sixZeros bool) int {
	prefix := []byte(key)
	for n := 0; ; n++ {
		input := strconv.AppendInt(prefix, int64(n), 10)
		sum := md5.Sum(input)
		if sum[0] == 0 && sum[1] == 0 && (sum[2] == 0 || !sixZeros && sum[2] < 16) {
			return n
		}
	}
}

func part01(key string) int { return mine(key, false) }
func part02(key string) int { return mine(key, true) }

func main() {
	input := strings.TrimSpace(strings.SplitN(string(file.Must(os.ReadFile("input.txt"))), "\n", 2)[0])
	fmt.Println(part01(input))
	fmt.Println(part02(input))
}
