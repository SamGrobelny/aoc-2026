package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/samgrobelny/aoc2026/aoc"
)

type ButtonCat string

const (
	CatValue ButtonCat = "value"
	CatMult  ButtonCat = "mult"
	CatDiv   ButtonCat = "div"
	CatSwap  ButtonCat = "swap"
	CatOct   ButtonCat = "oct"
	CatBksp  ButtonCat = "bksp"
)

var (
	catValueRegex = regexp.MustCompile(`^([0-9])$`)
	catMultRegex  = regexp.MustCompile(`^\*([0-9])$`)
	catDivRegex   = regexp.MustCompile(`^\/([0-9])$`)
	catSwapRegex  = regexp.MustCompile(`^([0-9])->([0-9])$`)
	catOctRegex   = regexp.MustCompile(`^oct$`)
	catBkspRegex  = regexp.MustCompile(`^bksp$`)
)

type Button struct {
	category ButtonCat
	values   []int
}

func NewButton(cat ButtonCat, values []int) Button {
	return Button{
		category: cat,
		values:   values,
	}
}

type Modifier struct {
	cat   ButtonCat
	regex *regexp.Regexp
}

func NewModifier(cat ButtonCat, regex *regexp.Regexp) Modifier {
	return Modifier{cat: cat, regex: regex}
}

var modifiers = []Modifier{
	NewModifier(CatValue, catValueRegex),
	NewModifier(CatMult, catMultRegex),
	NewModifier(CatDiv, catDivRegex),
	NewModifier(CatSwap, catSwapRegex),
	NewModifier(CatOct, catOctRegex),
	NewModifier(CatBksp, catBkspRegex),
}

func categorize(button string) Button {
	for _, m := range modifiers {
		if m.regex.MatchString(button) {
			matches := m.regex.FindStringSubmatch(button)
			matches = matches[1:]
			values := []int{}
			for _, m := range matches {
				value, err := strconv.Atoi(m)
				if err != nil {
					fmt.Println("error parsing int")
				}
				values = append(values, value)
			}
			return NewButton(m.cat, values)
		}
	}

	return Button{}
}
func calcButton(sum int, button Button) (int, bool) {
	result := sum
	switch button.category {
	case CatValue:
		result = result*10 + button.values[0]
	case CatMult:
		result *= button.values[0]
	case CatDiv:
		result /= button.values[0]
	case CatSwap:
		str := strconv.Itoa(result)
		orig := strconv.Itoa(button.values[0])
		rep := strconv.Itoa(button.values[1])
		result, _ = strconv.Atoi(strings.ReplaceAll(str, orig, rep))
	case CatOct:
		result, _ = strconv.Atoi(strconv.FormatInt(int64(result), 8))
	case CatBksp:
		result /= 10
	}

	if result > 9999 {
		return sum, true
	}
	return result, false
}

func calcButtons(buttons []Button) int {
	result := 0
	for _, b := range buttons {
		result, _ = calcButton(result, b)
	}
	return result
}

func findSum(combo []Button, buttons []Button, seen map[int]struct{}, result int, depth int) int {
	// 19034
	sum := calcButtons(combo)
	for _, b := range buttons {
		newCombo := append(combo, b)
		newComboSum, overflowed := calcButton(sum, b)

		if overflowed {
			continue
		}

		_, ok := seen[newComboSum]
		if !ok {
			result += newComboSum
			seen[newComboSum] = struct{}{}
		}

		if (depth <= 0 && !ok) || len(newCombo) < depth {
			result += findSum(newCombo, buttons, seen, 0, depth)
		}
	}
	return result
}

func part1(input []string) int {
	var buttons []Button
	for _, b := range input {
		cat := categorize(b)
		buttons = append(buttons, cat)
	}

	seen := make(map[int]struct{})
	return findSum([]Button{}, buttons, seen, 0, 3)
}

func part2(input []string) int {
	var buttons []Button
	for _, b := range input {
		cat := categorize(b)
		buttons = append(buttons, cat)
	}

	seen := make(map[int]struct{})
	return findSum([]Button{}, buttons, seen, 0, -1)
}

func main() {
	input := aoc.Parse("input.txt", func(s string) (string, error) {
		return s, nil
	})[0]

	input = strings.ReplaceAll(input, "[", "")
	input = strings.ReplaceAll(input, "]", "")

	buttons := strings.Fields(input)

	fmt.Printf("part 1: %d\n", part1(buttons))
	fmt.Printf("part 2: %d\n", part2(buttons))
}
