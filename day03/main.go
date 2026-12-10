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
	return countSquares(strings.Fields(in), false)
}

func part2(in string) int {
	return countSquares(strings.Fields(in), true)
}

// Each square is found from one corner plus a step (down, right) to the next
// corner. Turning that step 90 degrees gives the other two corners.
func countSquares(grid []string, rotated bool) int {
	height, width := len(grid), len(grid[0])
	isTree := func(row, col int) bool {
		return row >= 0 && row < height && col >= 0 && col < width && grid[row][col] == '#'
	}

	maxDown := 0
	if rotated {
		maxDown = height - 1
	}

	count := 0
	for row := range height {
		for col := range width {
			if !isTree(row, col) {
				continue
			}
			for down := 0; down <= maxDown; down++ {
				for right := 1; right < width; right++ {
					if isTree(row+down, col+right) &&
						isTree(row+down-right, col+right+down) &&
						isTree(row-right, col+down) {
						count++
					}
				}
			}
		}
	}
	return count
}
