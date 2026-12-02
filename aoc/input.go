package aoc

import (
	"iter"
	"log"
	"os"
	"strings"
)

func Input(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func Lines(path string) iter.Seq[string] {
	return func(yield func(string) bool) {
		for line := range strings.Lines(Input(path)) {
			line = strings.TrimRight(line, "\r\n")
			if line == "" {
				continue
			}
			if !yield(line) {
				return
			}
		}
	}
}

func Parse[T any](path string, fn func(string) (T, error)) []T {
	var out []T
	for line := range Lines(path) {
		v, err := fn(line)
		if err != nil {
			log.Fatalf("parse %q: %v", line, err)
		}
		out = append(out, v)
	}
	return out
}
