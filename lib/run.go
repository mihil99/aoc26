package lib

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Run is the entrypoint for every day. Usage of the compiled day:
//
//	dayNN [-p 1|2] [input file]
//
// The input file defaults to input.txt next to the calling main.go.
// Answers go to stdout as "part1: X", timings to stderr.
// A part that returns nil (not implemented yet) is skipped.
func Run(part1, part2 func(string) any) {
	part := flag.Int("p", 0, "only run this part (1 or 2)")
	flag.Parse()

	path := flag.Arg(0)
	if path == "" {
		_, file, _, _ := runtime.Caller(1)
		path = filepath.Join(filepath.Dir(file), "input.txt")
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, "read input:", err)
		os.Exit(1)
	}
	in := strings.TrimRight(string(raw), "\n")

	for i, f := range []func(string) any{part1, part2} {
		if *part != 0 && *part != i+1 {
			continue
		}
		runPart(i+1, f, in)
	}
}

func runPart(n int, f func(string) any, in string) {
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "part%d PANIC: %v\n%s", n, r, debug.Stack())
		}
	}()
	start := time.Now()
	res := f(in)
	if res == nil {
		return
	}
	fmt.Printf("part%d: %v\n", n, res)
	fmt.Fprintf(os.Stderr, "  (part%d took %s)\n", n, time.Since(start).Round(time.Microsecond))
}
