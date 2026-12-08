package main

import (
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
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
	ids := byCount(in)
	return ids[0] * ids[1] * ids[2]
}

func part2(in string) int {
	ids := byCount(in)
	n := len(ids)
	return ids[n-1] * ids[n-2] * ids[n-3]
}

func byCount(in string) []int {
	c := map[int]int{}
	for _, s := range strings.Fields(in) {
		n, _ := strconv.Atoi(s)
		c[n]++
	}
	ids := slices.Collect(maps.Keys(c))
	slices.SortFunc(ids, func(a, b int) int { return c[b] - c[a] })
	return ids
}
