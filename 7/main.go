package main

import (
	"fmt"
	"regexp"
	"strconv"

	"github.com/samgrobelny/aoc2026/aoc"
)

type instKind string

const (
	kindLocation instKind = "loc"
	kindOffset   instKind = "offset"
	kindBetween  instKind = "between"
)

type instructionPattern struct {
	kind  instKind
	regex *regexp.Regexp
}

func newInstructionPattern(kind instKind, regex regexp.Regexp) instructionPattern {
	return instructionPattern{kind: kind, regex: &regex}
}

var instructionPatterns = []instructionPattern{
	newInstructionPattern(kindLocation, *regexp.MustCompile(`^(\w+) is at (\d+),(\d+)$`)),
	newInstructionPattern(kindOffset, *regexp.MustCompile(`^(\w+) is ([?+-]\d+),([?+-]\d+) from (\w+)$`)),
	newInstructionPattern(kindBetween, *regexp.MustCompile(`^(\w+) is between (\w+) and (\w+)$`)),
}

type instruction interface {
	isInstruction()
}

type locationInstruction struct {
	x int
	y int
}

func (locationInstruction) isInstruction() {}

type offsetInstruction struct {
	from string
	xOff int
	yOff int
}

func (offsetInstruction) isInstruction() {}

type betweenInstruction struct {
	first  string
	second string
}

func (betweenInstruction) isInstruction() {}

func parseInstructions(lines []string) map[string]instruction {
	result := make(map[string]instruction)
	for _, l := range lines {
		for _, p := range instructionPatterns {
			if p.regex.MatchString(l) {
				matches := p.regex.FindStringSubmatch(l)[1:]
				var inst instruction
				switch p.kind {
				case kindLocation:
					x, _ := strconv.Atoi(matches[1])
					y, _ := strconv.Atoi(matches[2])
					inst = locationInstruction{x: x, y: y}
				case kindOffset:
					xOff, _ := strconv.Atoi(matches[1][1:]) // +-
					if matches[1][0] == '-' {
						xOff *= -1
					}

					yOff, _ := strconv.Atoi(matches[2][1:]) // +-
					if matches[2][0] == '-' {
						yOff *= -1
					}

					inst = offsetInstruction{from: matches[3], xOff: xOff, yOff: yOff}
				case kindBetween:
					inst = betweenInstruction{first: matches[1], second: matches[2]}
				default:
					panic(fmt.Sprintf("unknown: %T", inst))
				}
				result[matches[0]] = inst
				break
			}
		}
	}
	return result
}

type point struct {
	x int
	y int
}

func resolveCoords(inst instruction, m map[string]instruction) point {
	var result point
	switch v := inst.(type) {
	case locationInstruction:
		return point{v.x, v.y}
	case offsetInstruction:
		initial := resolveCoords(m[v.from], m)
		return point{initial.x + v.xOff, initial.y + v.yOff}
	case betweenInstruction:
		first := resolveCoords(m[v.first], m)
		second := resolveCoords(m[v.second], m)
		return point{x: (first.x + second.x) / 2, y: (first.y + second.y) / 2}
	}
	return result
}

func part1(lines []string) point {
	instructions := parseInstructions(lines)
	shovel := instructions["SHOVEL"]
	pos := resolveCoords(shovel, instructions)
	return pos
}

func main() {
	input := aoc.Parse("input.txt", func(s string) (string, error) {
		return s, nil
	})

	fmt.Printf("part 1: %+v\n", part1(input))
}
