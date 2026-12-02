package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/samgrobelny/aoc2026/aoc"
)

type entry struct {
	value int
	count int
}

func main() {
	counts := make(map[int]int)
	for _, v := range aoc.Parse("input.txt", strconv.Atoi) {
		counts[v]++
	}

	entries := make([]entry, 0, len(counts))
	for k, v := range counts {
		entries = append(entries, entry{value: k, count: v})
	}

	slices.SortFunc(entries, func(a, b entry) int {
		if res := cmp.Compare(b.count, a.count); res != 0 {
			return res
		}
		return cmp.Compare(a.value, b.value)
	})

	// part 1
	final := 1
	for _, v := range entries[:3] {
		final *= v.value
	}
	fmt.Printf("part 1: %d\n", final)

	// part 2
	final = 1
	for _, v := range entries[len(entries)-3:] {
		final *= v.value
	}
	fmt.Printf("part 2: %d\n", final)
}
