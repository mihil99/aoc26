package main

import (
	"flag"
	"fmt"
	"os"
	"slices"
	"strings"
)

func solve(in string) any {
	loop := []rune("roygbv")
	loopLength := len(loop)
	cur := 0
	total := 0
	for _, next := range in {
		for {
			cur = (cur + 1) % loopLength
			total++
			if loop[cur] == next {
				break
			}
		}
	}
	return total
}

func solve2(in string) any {
	loop := []rune("roygbv")
	counts := make(map[rune]int)
	for _, v := range in {
		counts[v]++
	}
	bestOptions := make(map[rune][]rune)
	for i, r := range loop {
		a := slices.Clone(loop[:i])
		b := slices.Clone(loop[i+1:])
		slices.Reverse(a)
		slices.Reverse(b)
		bestOptions[r] = slices.Concat([]rune{loop[i]}, a, b)
	}
	newProgram := make([]rune, 0, len(in))
	cur := 'r'
	for {
		bestOptionForCur := bestOptions[cur]
		for _, option := range bestOptionForCur {
			if count, ok := counts[option]; ok {
				if option == cur {
					delete(counts, option)
					newProgram = slices.Concat(newProgram, slices.Repeat([]rune{cur}, count))
				} else {
					counts[option]--
					if counts[option] == 0 {
						delete(counts, option)
					}
					newProgram = append(newProgram, option)
					cur = option
					break
				}
			}
		}
		if len(counts) == 0 {
			break
		}
	}
	return solve(string(newProgram))
}

func part1(in string) any {
	return solve(in)
}

func part2(in string) any {
	return solve2(in)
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
