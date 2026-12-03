package main

import (
	"fmt"

	"github.com/samgrobelny/aoc2026/aoc"
)

func part1(grid [][]rune) int {
	rows := len(grid)
	normalSquares := 0
	for r := range rows {
		var treeCols []int
		for c := range len(grid[r]) {
			if grid[r][c] == '#' {
				treeCols = append(treeCols, c)
			}
		}

		for i := 0; i < len(treeCols); i++ {
			t1 := treeCols[i]
			for j := i + 1; j < len(treeCols); j++ {
				t2 := treeCols[j]
				dist := t2 - t1

				if r+dist < rows && grid[r+dist][t1] == '#' && grid[r+dist][t2] == '#' {
					normalSquares++
				}
			}
		}
	}
	return normalSquares
}

func part2(grid [][]rune) int {
	weirdSquares := 0
	for r := range len(grid) {
		for c := range len(grid[0]) {
			off := 1
			squareCount := 0
			for r+off < len(grid) && c+off < len(grid[0]) {
				for rotation := range off {
					if grid[r][c+rotation] == '#' && grid[r+off-rotation][c] == '#' && grid[r+off][c+off-rotation] == '#' && grid[r+rotation][c+off] == '#' {
						squareCount++
					}
				}

				off++
			}
			weirdSquares += squareCount
		}
	}
	return weirdSquares
}

func main() {
	grid := aoc.Parse("input.txt", func(s string) ([]rune, error) {
		return []rune(s), nil
	})

	fmt.Printf("part 1: %d\n", part1(grid))

	fmt.Printf("part 2: %d\n", part2(grid))
}
