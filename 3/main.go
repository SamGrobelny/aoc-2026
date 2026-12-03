package main

import (
	"fmt"

	"github.com/samgrobelny/aoc2026/aoc"
)

func main() {
	grid := aoc.Parse("input.txt", func(s string) ([]rune, error) {
		return []rune(s), nil
	})

	// part 1
	normalSquares := 0
	for r := range len(grid) {
		for c := range len(grid[0]) {
			if grid[r][c] != '#' {
				continue
			}

			rOff := 1
			cOff := 1
			squareCount := 0
			for r+rOff < len(grid) && c+cOff < len(grid[0]) {
				if grid[r+rOff][c] == '#' && grid[r+rOff][c+cOff] == '#' && grid[r][c+cOff] == '#' {
					squareCount++
				}

				rOff++
				cOff++
			}
			normalSquares += squareCount
		}
	}
	fmt.Printf("part 1: %d\n", normalSquares)

	// part 2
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
	fmt.Printf("part 2: %d\n", weirdSquares)
}
