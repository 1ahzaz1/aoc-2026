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
	pos, dist := 0, 0
	for _, c := range in {
		next := strings.IndexRune("roygbv", c)
		dist += (next-pos+5)%6 + 1
		pos = next
	}
	return dist
}

func part2(in string) int {
	left := [6]int{}
	for _, c := range in {
		left[strings.IndexRune("roygbv", c)]++
	}
	pos, dist := 0, 0
	for range in {
		for k := range 6 {
			next := (pos - k + 6) % 6
			if left[next] > 0 {
				left[next]--
				dist += 6 - k
				pos = next
				break
			}
		}
	}
	return dist
}
