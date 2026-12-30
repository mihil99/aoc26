package lib

import (
	"cmp"
	"container/heap"
	"fmt"
	"os"
	"slices"
)

type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~float32 | ~float64
}

func Abs[T Number](x T) T {
	if x < 0 {
		return -x
	}
	return x
}

func Sign(x int) int { return cmp.Compare(x, 0) }

func Sum[T Number](xs []T) T {
	var s T
	for _, x := range xs {
		s += x
	}
	return s
}

func Prod[T Number](xs []T) T {
	var s T = 1
	for _, x := range xs {
		s *= x
	}
	return s
}

func GCD(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return Abs(a)
}

func LCM(xs ...int) int {
	l := 1
	for _, x := range xs {
		l = l / GCD(l, x) * x
	}
	return l
}

// Mod is the always-non-negative modulo.
func Mod(a, m int) int { return ((a % m) + m) % m }

func Pow(b, e int) int {
	r := 1
	for ; e > 0; e-- {
		r *= b
	}
	return r
}

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, len(xs))
	for i, x := range xs {
		out[i] = f(x)
	}
	return out
}

func Filter[T any](xs []T, f func(T) bool) []T {
	var out []T
	for _, x := range xs {
		if f(x) {
			out = append(out, x)
		}
	}
	return out
}

func Count[T any](xs []T, f func(T) bool) int {
	n := 0
	for _, x := range xs {
		if f(x) {
			n++
		}
	}
	return n
}

// Counter counts occurrences.
func Counter[T comparable](xs []T) map[T]int {
	m := map[T]int{}
	for _, x := range xs {
		m[x]++
	}
	return m
}

// Transpose flips rows and columns of a rectangular matrix.
func Transpose[T any](m [][]T) [][]T {
	if len(m) == 0 {
		return nil
	}
	out := make([][]T, len(m[0]))
	for x := range out {
		out[x] = make([]T, len(m))
		for y := range m {
			out[x][y] = m[y][x]
		}
	}
	return out
}

func Sorted[T cmp.Ordered](xs []T) []T {
	c := slices.Clone(xs)
	slices.Sort(c)
	return c
}

// Set is a simple hash set.
type Set[T comparable] map[T]struct{}

func NewSet[T comparable](xs ...T) Set[T] {
	s := Set[T]{}
	for _, x := range xs {
		s[x] = struct{}{}
	}
	return s
}
func (s Set[T]) Add(x T)      { s[x] = struct{}{} }
func (s Set[T]) Has(x T) bool { _, ok := s[x]; return ok }
func (s Set[T]) Del(x T)      { delete(s, x) }
func (s Set[T]) Len() int     { return len(s) }

// PQ is a min-priority queue. Push items with a priority, Pop the lowest.
type PQ[T any] struct{ h pqHeap[T] }

type pqItem[T any] struct {
	v T
	p int
}
type pqHeap[T any] []pqItem[T]

func (h pqHeap[T]) Len() int           { return len(h) }
func (h pqHeap[T]) Less(i, j int) bool { return h[i].p < h[j].p }
func (h pqHeap[T]) Swap(i, j int)      { h[i], h[j] = h[j], h[i] }
func (h *pqHeap[T]) Push(x any)        { *h = append(*h, x.(pqItem[T])) }
func (h *pqHeap[T]) Pop() any {
	old := *h
	it := old[len(old)-1]
	*h = old[:len(old)-1]
	return it
}

func (q *PQ[T]) Push(v T, prio int) { heap.Push(&q.h, pqItem[T]{v, prio}) }
func (q *PQ[T]) Pop() (T, int) {
	it := heap.Pop(&q.h).(pqItem[T])
	return it.v, it.p
}
func (q *PQ[T]) Len() int { return len(q.h) }

// Dijkstra returns the distance from start to every reachable node.
// next yields neighbors with edge cost.
func Dijkstra[T comparable](start T, next func(T, func(T, int))) map[T]int {
	dist := map[T]int{start: 0}
	var q PQ[T]
	q.Push(start, 0)
	for q.Len() > 0 {
		u, d := q.Pop()
		if d > dist[u] {
			continue
		}
		next(u, func(v T, w int) {
			nd := d + w
			if old, ok := dist[v]; !ok || nd < old {
				dist[v] = nd
				q.Push(v, nd)
			}
		})
	}
	return dist
}

// BFS returns the step count from start to every reachable node.
func BFS[T comparable](start T, next func(T, func(T))) map[T]int {
	dist := map[T]int{start: 0}
	q := []T{start}
	for len(q) > 0 {
		u := q[0]
		q = q[1:]
		next(u, func(v T) {
			if _, ok := dist[v]; !ok {
				dist[v] = dist[u] + 1
				q = append(q, v)
			}
		})
	}
	return dist
}

// Memo wraps a recursive function with a cache:
//
//	var f func(int) int
//	f = Memo(func(n int) int { ... f(n-1) ... })
func Memo[K comparable, V any](f func(K) V) func(K) V {
	cache := map[K]V{}
	return func(k K) V {
		if v, ok := cache[k]; ok {
			return v
		}
		v := f(k)
		cache[k] = v
		return v
	}
}

// Dbg prints to stderr so it never pollutes answers.
func Dbg(a ...any) { fmt.Fprintln(os.Stderr, a...) }
