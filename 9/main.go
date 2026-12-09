package main

import (
	"fmt"
	"strings"

	"github.com/samgrobelny/aoc2026/aoc"
)

type neighborState string

const (
	stateBlocked   neighborState = "blocked"
	statePossible  neighborState = "possible"
	stateConfirmed neighborState = "confirmed"
)

type point struct {
	r int
	c int
}

var offsets = [][]int{
	{1, 0},  // down -> down + right = {1, 1}
	{-1, 0}, // up
	{0, 1},  // right
	{0, -1}, // left
}

var vertDirs = map[int]string{
	1:  "d",
	-1: "u",
}

var horizDirs = map[int]string{
	1:  "r",
	-1: "l",
}

var confirmedRelations = [][]string{
	{"", "|F7", ""},    // rOff == -1
	{"-FL", "", "-7J"}, // rOff == 0
	{"", "|LJ", ""},    // rOff == 1
}

var traceTimes = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func computeTrace(confirmed, possible [][]int) byte {
	combined := append(confirmed, possible...)
	key := ""
	for _, p := range combined {
		if p[0] == 0 {
			key += horizDirs[p[1]]
		} else {
			key += vertDirs[p[0]]
		}
	}

	var result byte
	switch key {
	case "lr", "rl":
		result = '-'
	case "ud", "du":
		result = '|'
	case "dr", "rd":
		result = 'F'
	case "dl", "ld":
		result = '7'
	case "ur", "ru":
		result = 'L'
	case "ul", "lu":
		result = 'J'
	}
	return result
}

func determineState(origin point, rOff, cOff int, mainboard [][]byte) neighborState {
	r := origin.r + rOff
	c := origin.c + cOff

	if r >= len(mainboard) || r < 0 {
		return stateBlocked
	}
	if c >= len(mainboard[0]) || c < 0 {
		return stateBlocked
	}

	trace := mainboard[r][c]

	if trace == '.' {
		return statePossible
	}

	if strings.IndexByte(confirmedRelations[rOff+1][cOff+1], trace) >= 0 {
		return stateConfirmed
	}

	return stateBlocked
}

func calculateTime(mainboard [][]byte) int {
	sum := 0
	for r := range mainboard {
		for c := range mainboard[r] {
			base := traceTimes[mainboard[r][c]]
			posFactor := 1 + r + 1000*c
			sum += base * posFactor
		}
	}
	return sum
}

func part1(mainboard [][]byte) int {
	damaged := []point{}
	for r := range mainboard {
		for c := range mainboard[r] {
			if mainboard[r][c] == '.' {
				damaged = append(damaged, point{r: r, c: c})
			}
		}
	}

	solved := true
	solvedCount := 0
	for solved {
		solved = false
		undetermined := []point{}
		for _, p := range damaged {
			confirmed := [][]int{}
			possible := [][]int{}
			for _, o := range offsets {
				rOff := o[0]
				cOff := o[1]

				state := determineState(p, rOff, cOff, mainboard)
				switch state {
				case statePossible:
					possible = append(possible, []int{rOff, cOff})
				case stateConfirmed:
					confirmed = append(confirmed, []int{rOff, cOff})
				}
			}

			if len(confirmed) == 2 {
				mainboard[p.r][p.c] = computeTrace(confirmed, [][]int{})
				solved = true
				solvedCount++
			} else if len(possible)+len(confirmed) == 2 {
				mainboard[p.r][p.c] = computeTrace(confirmed, possible)
				solved = true
				solvedCount++
			} else if len(possible)+len(confirmed) > 2 {
				undetermined = append(undetermined, p)
			}
		}
		damaged = undetermined
	}
	return calculateTime(mainboard)
}

func part2(mainboard [][]byte) int {
	return -1
}

func main() {
	mainboard := aoc.Parse("input.txt", func(s string) ([]byte, error) {
		return []byte(s), nil
	})

	example := aoc.Parse("example.txt", func(s string) ([]byte, error) {
		return []byte(s), nil
	})

	fmt.Printf("part 1: %d\n", part1(mainboard))
	fmt.Printf("part 2: %d\n", part2(example))
}
