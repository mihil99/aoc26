package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func solve1(in string) any {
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

func part1(in string) any {
	return solve1(in)
}

func part2(in string) any {
	return nil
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
