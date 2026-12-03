package main

import (
	"fmt"

	"github.com/samgrobelny/aoc2026/aoc"
)

func part1(grid [][]rune) int {
	normalSquares := 0
	for r := range len(grid) {
		for c := range len(grid[0]) {
			if grid[r][c] != '#' {
				continue
			}

			off := 1
			squareCount := 0
			for r+off < len(grid) && c+off < len(grid[0]) {
				if grid[r+off][c] == '#' && grid[r+off][c+off] == '#' && grid[r][c+off] == '#' {
					squareCount++
				}

				off++
			}
			normalSquares += squareCount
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
