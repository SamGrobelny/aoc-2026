package main

import (
	"fmt"
	"maps"
	"slices"

	"github.com/samgrobelny/aoc2026/aoc"
)

func computeDistance(from rune, to rune, order map[rune]int) int {
	length := len(order)
	start := order[from]
	end := order[to]

	var result int
	switch {
	case start == end:
		result = length
	case end < start:
		remaining := length - start
		result = remaining + end
	default:
		result = end - start
	}
	return result
}

func main() {
	wpList := []rune{'r', 'o', 'y', 'g', 'b', 'v'}
	waypoints := make(map[rune]int)
	for i, v := range wpList {
		waypoints[v] = i + 1
	}

	line := aoc.Parse("input.txt", func(s string) ([]rune, error) {
		return []rune(s), nil
	})[0]

	// part 1
	pos := rune('r')
	total := 0
	for _, w := range line {
		total += computeDistance(pos, w, waypoints)
		pos = w
	}
	fmt.Printf("part 1: %d\n", total)

	// part 2
	reg := make(map[rune]int)
	for _, r := range line {
		reg[r]++
	}

	total = 0
	pos = rune('r')
	for len(reg) > 0 {
		options := slices.Collect(maps.Keys(reg))

		best := options[0]
		for _, o := range options {
			if computeDistance(pos, o, waypoints) > computeDistance(pos, best, waypoints) {
				best = o
			}
		}

		total += computeDistance(pos, best, waypoints)
		reg[best]--
		if reg[best] > 0 {
			total += reg[best] * len(waypoints)
		}
		delete(reg, best)
		pos = best
	}

	fmt.Printf("part 2: %d\n", total)
}
