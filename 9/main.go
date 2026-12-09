package main

import (
	"fmt"
	"slices"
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

type direction struct {
	name byte // 'u', 'd', 'l', 'r'
	r    int
	c    int
}

var directions = []direction{
	{'d', 1, 0},
	{'u', -1, 0},
	{'r', 0, 1},
	{'l', 0, -1},
}

var opposite = map[byte]byte{'u': 'd', 'd': 'u', 'l': 'r', 'r': 'l'}

var connects = map[byte]string{
	'|': "ud",
	'-': "lr",
	'F': "dr",
	'7': "dl",
	'L': "ur",
	'J': "ul",
}

var traceTimes = map[byte]int{
	'|': 2,
	'-': 3,
	'F': 5,
	'7': 7,
	'L': 11,
	'J': 13,
}

func clone(b [][]byte) [][]byte {
	out := make([][]byte, len(b))
	for i := range b {
		out[i] = slices.Clone(b[i])
	}
	return out
}

func shapeFor(dirs []byte) byte {
	for tile, conn := range connects {
		if strings.IndexByte(conn, dirs[0]) >= 0 && strings.IndexByte(conn, dirs[1]) >= 0 {
			return tile
		}
	}
	return 0
}

func determineState(origin point, d direction, board [][]byte) neighborState {
	r := origin.r + d.r
	c := origin.c + d.c

	if r >= len(board) || r < 0 {
		return stateBlocked
	}
	if c >= len(board[0]) || c < 0 {
		return stateBlocked
	}

	trace := board[r][c]
	if trace == '.' {
		return statePossible
	}

	if strings.IndexByte(connects[trace], opposite[d.name]) >= 0 {
		return stateConfirmed
	}
	return stateBlocked
}

func neighbors(p point, board [][]byte) (confirmed, possible []byte) {
	for _, d := range directions {
		switch determineState(p, d, board) {
		case statePossible:
			possible = append(possible, d.name)
		case stateConfirmed:
			confirmed = append(confirmed, d.name)
		}
	}
	return confirmed, possible
}

func deduce(board [][]byte) []point {
	damaged := []point{}
	for r := range board {
		for c := range board[r] {
			if board[r][c] == '.' {
				damaged = append(damaged, point{r: r, c: c})
			}
		}
	}

	solved := true
	for solved {
		solved = false
		unsolved := []point{}
		for _, p := range damaged {
			confirmed, possible := neighbors(p, board)

			switch {
			case len(confirmed) == 2:
				board[p.r][p.c] = shapeFor(confirmed)
				solved = true
			case len(confirmed)+len(possible) == 2:
				board[p.r][p.c] = shapeFor(append(confirmed, possible...))
				solved = true
			default:
				unsolved = append(unsolved, p)
			}
		}
		damaged = unsolved
	}
	return damaged
}

func calculateTime(board [][]byte) int {
	sum := 0
	for r := range board {
		for c := range board[r] {
			sum += traceTimes[board[r][c]] * (1 + r + 1000*c)
		}
	}
	return sum
}

func part1(board [][]byte) int {
	deduce(board)
	return calculateTime(board)
}

func part2(board [][]byte) int {
	deduce(board)
	return -1
}

func main() {
	mainboard := aoc.Parse("input.txt", func(s string) ([]byte, error) {
		return []byte(s), nil
	})

	example := aoc.Parse("example.txt", func(s string) ([]byte, error) {
		return []byte(s), nil
	})

	fmt.Printf("part 1: %d\n", part1(clone(mainboard)))
	fmt.Printf("part 2: %d\n", part2(clone(example)))
}
