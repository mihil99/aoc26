package lib

import (
	"regexp"
	"strconv"
	"strings"
)

// Lines splits input into lines.
func Lines(s string) []string { return strings.Split(s, "\n") }

// Blocks splits input on blank lines.
func Blocks(s string) []string { return strings.Split(s, "\n\n") }

// Atoi parses an int and panics on failure.
func Atoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}

var intRe = regexp.MustCompile(`-?\d+`)
var uintRe = regexp.MustCompile(`\d+`)

// Ints extracts every (possibly negative) integer from s.
func Ints(s string) []int {
	return mapStr(intRe.FindAllString(s, -1))
}

// UInts extracts every unsigned integer from s ("1-5" gives 1, 5).
func UInts(s string) []int {
	return mapStr(uintRe.FindAllString(s, -1))
}

func mapStr(ss []string) []int {
	out := make([]int, len(ss))
	for i, x := range ss {
		out[i] = Atoi(x)
	}
	return out
}

// IntLines gives Ints for each line.
func IntLines(s string) [][]int {
	ls := Lines(s)
	out := make([][]int, len(ls))
	for i, l := range ls {
		out[i] = Ints(l)
	}
	return out
}

// Digits turns "1234" into [1 2 3 4].
func Digits(s string) []int {
	out := make([]int, 0, len(s))
	for _, c := range s {
		if c >= '0' && c <= '9' {
			out = append(out, int(c-'0'))
		}
	}
	return out
}

// Cut splits s around the first sep and panics when sep is missing.
func Cut(s, sep string) (string, string) {
	a, b, ok := strings.Cut(s, sep)
	if !ok {
		panic("separator " + strconv.Quote(sep) + " not found in " + strconv.Quote(s))
	}
	return a, b
}
