package main

import (
	"flag"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func solve(in string, cmp func(a, b int) int, amountToMultiply int) int {
	counts := make(map[int]int)
	for _, line := range strings.Split(in, "\n") {
		num, _ := strconv.Atoi(line)
		counts[num]++
	}

	keys := slices.Collect(maps.Keys(counts))
	slices.SortFunc(keys, func(a, b int) int { return cmp(counts[a], counts[b]) })

	total := 1
	for i := range amountToMultiply {
		total *= keys[i]
	}
	return total
}

func part1(in string) any {
	return solve(in, func(a, b int) int { return b - a }, 3)
}

func part2(in string) any {
	return solve(in, func(a, b int) int { return a - b }, 3)
}

// usage: dayNN [-p 1|2] [input file]. Answers go to stdout as "partN: X";
// a part returning nil prints "-" to stderr. Print debug output to stderr.
func main() {
	p := flag.Int("p", 0, "only run this part")
	flag.Parse()
	path := flag.Arg(0)
	if path == "" {
		path = "input.txt"
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	in := strings.TrimRight(string(raw), "\n")
	for i, f := range []func(string) any{part1, part2} {
		if *p == 0 || *p == i+1 {
			if r := f(in); r != nil {
				fmt.Printf("part%d: %v\n", i+1, r)
			} else {
				fmt.Fprintf(os.Stderr, "part%d: -\n", i+1)
			}
		}
	}
}
