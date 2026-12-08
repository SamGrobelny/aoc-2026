package main

import (
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"

	"github.com/samgrobelny/aoc2026/aoc"
)

func computePassword(seed []byte, start int, length int) string {
	cloned := slices.Clone(seed)
	n := 1
	offset := 0
	for n <= start {
		reversed := slices.Clone(cloned[offset:n])
		slices.Reverse(reversed)

		if n >= start {
			offset++
		}
		if offset == 0 {
			cloned = cloned[1:]
		}

		cloned = append(cloned, reversed...)
		n++
	}
	return string(cloned[:length])
}

func stepContaining(seqPos, seedLen int) int {
	r := seqPos - seedLen
	stepNum := int((1 + math.Sqrt(float64(1+8*r))) / 2)
	for stepNum > 1 && stepNum*(stepNum-1)/2 > r {
		stepNum--
	}
	for (stepNum+1)*stepNum/2 <= r {
		stepNum++
	}
	return stepNum
}

func letterAt(seed []byte, seqPos int) byte {
	seedLen := len(seed)
	for seqPos >= seedLen {
		stepNum := stepContaining(seqPos, seedLen)
		stepPos := seqPos - (seedLen + stepNum*(stepNum-1)/2)
		seqPos = 2*stepNum - 2 - stepPos
	}
	return seed[seqPos]
}

func part2(seed []byte, start int, length int) string {
	password := make([]byte, length)
	for i := range password {
		password[i] = letterAt(seed, start-1+i)
	}
	return string(password)
}

func part1(seed []byte, start int, length int) string {
	return computePassword(seed, start, length)
}

func main() {
	input := aoc.Parse("input.txt", func(s string) (string, error) {
		return s, nil
	})

	seed := []byte(regexp.MustCompile(`Seed: (\w+)`).FindStringSubmatch(input[0])[1])
	start, _ := strconv.Atoi(regexp.MustCompile(`Password start: (\d+)`).FindStringSubmatch(input[1])[1])
	length, _ := strconv.Atoi(regexp.MustCompile(`Password length: (\d+)`).FindStringSubmatch(input[2])[1])

	fmt.Printf("part 1: %s\n", part1(seed, start, length))
	fmt.Printf("part 2: %s\n", part2(seed, start+100000000000000, length))
}
