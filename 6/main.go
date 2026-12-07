package main

import (
	"fmt"
	"maps"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/samgrobelny/aoc2026/aoc"
)

type light struct {
	id          int
	connections int
}

type point struct {
	x int
	y int
}

type connection struct {
	id1 int
	id2 int
}

var instructionRegex = regexp.MustCompile(`^(\d+)-(\d+(?:,\d+)*)$`)

func parseInstruction(instruction string) []connection {
	matches := instructionRegex.FindStringSubmatch(instruction)
	id, err := strconv.Atoi(matches[1])
	if err != nil {
		fmt.Println("error parsing instruction id")
	}

	connections := []connection{}
	for c := range strings.SplitSeq(matches[2], ",") {
		parsed, err := strconv.Atoi(c)
		if err != nil {
			fmt.Println("error parsing instruction connection")
			break
		}
		connections = append(connections, connection{id1: id, id2: parsed})
	}
	return connections
}

func buildGrid(instructions []string) map[int][]int {
	grid := make(map[int][]int)
	for _, i := range instructions {
		connections := parseInstruction(i)
		for _, c := range connections {
			if !slices.Contains(grid[c.id1], c.id2) {
				grid[c.id1] = append(grid[c.id1], c.id2)
			}
			if !slices.Contains(grid[c.id2], c.id1) {
				grid[c.id2] = append(grid[c.id2], c.id1)
			}
		}
	}
	return grid
}

func removeEdge(grid map[int][]int, keys []int) {
	for _, k := range keys {
		connections := grid[k]

		for _, c := range connections {
			grid[c] = slices.DeleteFunc(grid[c], func(n int) bool {
				return n == k
			})
		}

		delete(grid, k)
	}
}

func part1(instructions []string) int {
	grid := buildGrid(instructions)
	keys := slices.Collect(maps.Keys(grid))

	for len(keys) > 1 {
		toRemove := []int{}
		for _, k := range keys {
			if len(grid[k]) == 2 || len(grid[k]) == 3 {
				toRemove = append(toRemove, k)
			}
		}

		removeEdge(grid, toRemove)
		keys = slices.Collect(maps.Keys(grid))
	}
	return keys[0]
}

func bfs(grid map[int][]int, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		key := queue[0]
		queue = queue[1:]

		for _, n := range grid[key] {
			if _, ok := dist[n]; !ok {
				queue = append(queue, n)
				dist[n] = dist[key] + 1
			}
		}
	}
	return dist
}

func part2(labels []string) int {
	grid := buildGrid(labels)
	n := int(math.Round(math.Sqrt(float64(len(grid)))))

	corners := []int{}
	for k, v := range grid {
		if len(v) == 2 {
			corners = append(corners, k)
		}
	}
	a := corners[0]
	dA := bfs(grid, a)

	var b int
	for _, c := range corners {
		if dA[c] == n-1 {
			b = c
			break
		}
	}
	dB := bfs(grid, b)

	local := make(map[int]point)
	for id := range grid {
		y := (dA[id] + dB[id] - (n - 1)) / 2
		local[id] = point{dA[id] - y, y}
	}

	transforms := []func(p point) point{
		func(p point) point { return point{p.x, p.y} },
		func(p point) point { return point{-p.x, p.y} },
		func(p point) point { return point{p.x, -p.y} },
		func(p point) point { return point{-p.x, -p.y} },
		func(p point) point { return point{p.y, p.x} },
		func(p point) point { return point{-p.y, p.x} },
		func(p point) point { return point{p.y, -p.x} },
		func(p point) point { return point{-p.y, -p.x} },
	}
	targets := map[int]point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}

	for _, t := range transforms {
		p1 := t(local[1])
		offset := point{targets[1].x - p1.x, targets[1].y - p1.y}
		place := func(id int) point {
			p := t(local[id])
			return point{p.x + offset.x, p.y + offset.y}
		}
		if place(2) == targets[2] && place(3) == targets[3] {
			ans := place(2026)
			fmt.Printf("light 2026 is at %d,%d\n", ans.x, ans.y)
			return ans.x
		}
	}
	return -1
}

func main() {
	input := aoc.Parse("input.txt", func(s string) (string, error) {
		return s, nil
	})

	fmt.Printf("part 1: %d\n", part1(input))
	fmt.Printf("part 2: %d\n", part2(input))
}
