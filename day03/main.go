package main

import (
	"flag"
	"fmt"
	"os"
	"strings"
)

func mapInputToGrid(in string) [][]bool {
	lines := strings.Split(in, "\n")
	rows := len(lines)
	cols := len(lines[0])
	grid := make([][]bool, rows)
	for r, line := range lines {
		grid[r] = make([]bool, cols)
		for c, val := range line {
			if val == '#' {
				grid[r][c] = true
			} else {
				grid[r][c] = false
			}
		}
	}
	return grid
}

func isSquare(grid [][]bool, r, c, s int) bool {
	return grid[r][c] && grid[r][c+s] && grid[r+s][c] && grid[r+s][c+s]
}

func countSquares(grid [][]bool) int {
	rows, cols := len(grid), len(grid[0])
	count := 0
	for r := range rows {
		for c := range cols {
			if !grid[r][c] {
				continue
			}
			for s := 1; r+s < rows && c+s < cols; s++ {
				if isSquare(grid, r, c, s) {
					count++
				}
			}
		}
	}
	return count
}

func countSquaresWithRotation(grid [][]bool) int {
	rows, cols := len(grid), len(grid[0])
	isTree := func(r, c int) bool { return r >= 0 && c >= 0 && r < rows && c < cols && grid[r][c] }
	isRotatedSquare := func(r, c, dr, dc int) bool {
		return isTree(r+dr, c+dc) && isTree(r+dr+dc, c+dc-dr) && isTree(r+dc, c-dr)
	}
	count := 0
	for r := range rows {
		for c := range cols {
			if !grid[r][c] {
				continue
			}
			for dr := 0; r+dr < rows; dr++ {
				for dc := 1; c+dc < cols; dc++ {
					if isRotatedSquare(r, c, dr, dc) {
						count++
					}
				}
			}
		}
	}
	return count
}

func solve(in string) any {
	grid := mapInputToGrid(in)
	return countSquares(grid)
}

func part1(in string) any {
	return solve(in)
}

func part2(in string) any {
	grid := mapInputToGrid(in)
	return countSquaresWithRotation(grid)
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
