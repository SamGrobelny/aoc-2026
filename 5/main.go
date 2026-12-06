package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/samgrobelny/aoc2026/aoc"
)

type ButtonKind string

const (
	KindAppend    ButtonKind = "append"
	KindMultiply  ButtonKind = "multiply"
	KindDivide    ButtonKind = "divide"
	KindReplace   ButtonKind = "replace"
	KindOctal     ButtonKind = "octal"
	KindBackspace ButtonKind = "backspace"
)

const unlimited = -1

type Button struct {
	kind ButtonKind
	args []int
}

func NewButton(kind ButtonKind, args []int) Button {
	return Button{
		kind: kind,
		args: args,
	}
}

type buttonPattern struct {
	kind  ButtonKind
	regex *regexp.Regexp
}

func newButtonPattern(kind ButtonKind, regex *regexp.Regexp) buttonPattern {
	return buttonPattern{kind: kind, regex: regex}
}

var buttonPatterns = []buttonPattern{
	newButtonPattern(KindAppend, regexp.MustCompile(`^([0-9])$`)),
	newButtonPattern(KindMultiply, regexp.MustCompile(`^\*([0-9])$`)),
	newButtonPattern(KindDivide, regexp.MustCompile(`^\/([0-9])$`)),
	newButtonPattern(KindReplace, regexp.MustCompile(`^([0-9])->([0-9])$`)),
	newButtonPattern(KindOctal, regexp.MustCompile(`^oct$`)),
	newButtonPattern(KindBackspace, regexp.MustCompile(`^bksp$`)),
}

func parseButton(label string) Button {
	for _, p := range buttonPatterns {
		if p.regex.MatchString(label) {
			matches := p.regex.FindStringSubmatch(label)
			matches = matches[1:]
			args := []int{}
			for _, arg := range matches {
				value, err := strconv.Atoi(arg)
				if err != nil {
					fmt.Println("error parsing int")
				}
				args = append(args, value)
			}
			return NewButton(p.kind, args)
		}
	}

	return Button{}
}

func press(display int, button Button) int {
	next := display
	switch button.kind {
	case KindAppend:
		next = next*10 + button.args[0]
	case KindMultiply:
		next *= button.args[0]
	case KindDivide:
		next /= button.args[0]
	case KindReplace:
		str := strconv.Itoa(next)
		from := strconv.Itoa(button.args[0])
		to := strconv.Itoa(button.args[1])
		next, _ = strconv.Atoi(strings.ReplaceAll(str, from, to))
	case KindOctal:
		next, _ = strconv.Atoi(strconv.FormatInt(int64(next), 8))
	case KindBackspace:
		next /= 10
	}

	if next > 9999 {
		return display
	}
	return next
}

func pressAll(buttons []Button) int {
	display := 0
	for _, b := range buttons {
		display = press(display, b)
	}
	return display
}

func sumReachable(presses []Button, buttons []Button, seen map[int]struct{}, maxPresses int) int {
	total := 0
	display := pressAll(presses)
	for _, b := range buttons {
		nextPresses := append(presses, b)
		next := press(display, b)

		_, alreadySeen := seen[next]
		if !alreadySeen {
			total += next
			seen[next] = struct{}{}
		}

		if (maxPresses == unlimited && !alreadySeen) || len(nextPresses) < maxPresses {
			total += sumReachable(nextPresses, buttons, seen, maxPresses)
		}
	}
	return total
}

func parseButtons(labels []string) []Button {
	var buttons []Button
	for _, label := range labels {
		buttons = append(buttons, parseButton(label))
	}
	return buttons
}

func part1(labels []string) int {
	seen := make(map[int]struct{})
	return sumReachable([]Button{}, parseButtons(labels), seen, 3)
}

func part2(labels []string) int {
	seen := make(map[int]struct{})
	return sumReachable([]Button{}, parseButtons(labels), seen, unlimited)
}

func main() {
	input := aoc.Parse("input.txt", func(s string) (string, error) {
		return s, nil
	})[0]

	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")

	labels := strings.Fields(input)

	fmt.Printf("part 1: %d\n", part1(labels))
	fmt.Printf("part 2: %d\n", part2(labels))
}
