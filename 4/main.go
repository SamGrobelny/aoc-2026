package main

import (
	"fmt"
	"slices"

	"github.com/samgrobelny/aoc2026/aoc"
)

func works(s1 []rune, s2 []rune) (bool, []rune) {
	// assume len(s1) >= len(s2)
	replaced := slices.Clone(s1)
	for i := range len(s2) {
		switch {
		case s1[i] == '?' && s2[i] != '?':
			replaced[i] = s2[i]
		case s1[i] != '?' && s2[i] != '?':
			if s2[i] != s1[i] {
				return false, []rune{}
			}
		default:
			continue
		}
	}
	return true, replaced
}

func part1(lines [][]rune) int {
	totalInstructions := 0
	for _, line := range lines {
		qCount := 0
		for _, c := range line {
			if c == '?' {
				qCount++
			}
		}
		if qCount == len(line) || qCount == len(line)-1 {
			totalInstructions += 1
			continue
		}

		seqLen := 1
		for seqLen < len(line) {
			seq := line[:seqLen]

			validSeq := true
			for i := seqLen; i < len(line); i += seqLen {
				start := i
				end := min(i+seqLen, len(line))

				works, newSeq := works(seq, line[start:end])

				if works {
					seq = newSeq
				} else {
					validSeq = false
					break
				}
			}

			if validSeq {
				break
			}
			seqLen++
		}

		totalInstructions += seqLen
	}
	return totalInstructions
}

func part2(line []rune) int {
	return -1
}

func main() {
	lines := aoc.Parse("input.txt", func(s string) ([]rune, error) {
		return []rune(s), nil
	})

	compacted := []rune{}
	for _, l := range lines {
		compacted = append(compacted, l...)
	}
	bigGuy := [][]rune{compacted}

	fmt.Printf("part 1: %d\n", part1(lines))

	fmt.Printf("part 2: %d\n", part1(bigGuy))
}
