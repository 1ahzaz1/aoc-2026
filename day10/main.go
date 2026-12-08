package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	f := "input.txt"
	if len(os.Args) > 1 {
		f = os.Args[1]
	}
	b, _ := os.ReadFile(f)
	in := strings.TrimSpace(string(b))
	fmt.Println(part1(in))
	fmt.Println(part2(in))
}

func part1(in string) int {
	return 0
}

func part2(in string) int {
	return 0
}
