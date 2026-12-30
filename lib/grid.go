package lib

import (
	"fmt"
	"strings"
)

// P is a 2D point: X is the column, Y is the row (Y grows down).
type P struct{ X, Y int }

func (a P) Add(b P) P      { return P{a.X + b.X, a.Y + b.Y} }
func (a P) Sub(b P) P      { return P{a.X - b.X, a.Y - b.Y} }
func (a P) Mul(k int) P    { return P{a.X * k, a.Y * k} }
func (a P) Manhattan() int { return Abs(a.X) + Abs(a.Y) }
func (a P) Dist(b P) int   { return a.Sub(b).Manhattan() }
func (a P) RotR() P        { return P{-a.Y, a.X} } // clockwise on screen
func (a P) RotL() P        { return P{a.Y, -a.X} }

var (
	Up    = P{0, -1}
	Down  = P{0, 1}
	Left  = P{-1, 0}
	Right = P{1, 0}
	Dirs4 = []P{Up, Right, Down, Left}
	Dirs8 = []P{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}
	// DirOf maps arrow and letter characters to directions.
	DirOf = map[byte]P{'^': Up, 'v': Down, '<': Left, '>': Right, 'U': Up, 'D': Down, 'L': Left, 'R': Right, 'N': Up, 'S': Down, 'W': Left, 'E': Right}
)

// Grid is a rectangular byte grid.
type Grid struct {
	W, H int
	C    [][]byte
}

func ParseGrid(s string) *Grid {
	ls := Lines(s)
	g := &Grid{W: len(ls[0]), H: len(ls), C: make([][]byte, len(ls))}
	for i, l := range ls {
		g.C[i] = []byte(l)
	}
	return g
}

func NewGrid(w, h int, fill byte) *Grid {
	g := &Grid{W: w, H: h, C: make([][]byte, h)}
	for y := range g.C {
		g.C[y] = []byte(strings.Repeat(string(fill), w))
	}
	return g
}

func (g *Grid) In(p P) bool { return p.X >= 0 && p.Y >= 0 && p.X < g.W && p.Y < g.H }

// At returns the byte at p, or 0 when p is outside the grid.
func (g *Grid) At(p P) byte {
	if !g.In(p) {
		return 0
	}
	return g.C[p.Y][p.X]
}

func (g *Grid) Set(p P, c byte) { g.C[p.Y][p.X] = c }

// All yields every point in reading order.
func (g *Grid) All(yield func(P, byte) bool) {
	for y := range g.H {
		for x := range g.W {
			if !yield(P{x, y}, g.C[y][x]) {
				return
			}
		}
	}
}

// Find returns the first point holding c.
func (g *Grid) Find(c byte) P {
	for p, v := range g.All {
		if v == c {
			return p
		}
	}
	panic(fmt.Sprintf("%q not in grid", c))
}

// FindAll returns every point holding c.
func (g *Grid) FindAll(c byte) []P {
	var out []P
	for p, v := range g.All {
		if v == c {
			out = append(out, p)
		}
	}
	return out
}

// Neighbors returns the in-bounds neighbors of p in the given directions.
func (g *Grid) Neighbors(p P, dirs []P) []P {
	out := make([]P, 0, len(dirs))
	for _, d := range dirs {
		if q := p.Add(d); g.In(q) {
			out = append(out, q)
		}
	}
	return out
}

func (g *Grid) Clone() *Grid {
	c := &Grid{W: g.W, H: g.H, C: make([][]byte, g.H)}
	for y := range g.C {
		c.C[y] = append([]byte(nil), g.C[y]...)
	}
	return c
}

func (g *Grid) String() string {
	var b strings.Builder
	for _, row := range g.C {
		b.Write(row)
		b.WriteByte('\n')
	}
	return b.String()
}

func (g *Grid) Print() { fmt.Print(g.String()) }
