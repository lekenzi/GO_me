package main

import (
	"cmp"
	"fmt"
)

func Map[T, U any](xs []T, f func(T) U) []U {
	out := make([]U, 0, len(xs))
	for _, x := range xs {
		out = append(out, f(x))
	}
	return out
}

type Number interface{ ~int | ~float64 } // a constraint: a set of types

func Sum[T Number](xs []T) T {
	var total T // the zero value of whatever T is
	for _, x := range xs {
		total += x
	}
	return total
}

func Largest[T cmp.Ordered](a, b T) T { return max(a, b) }

type Stack[T any] struct{ items []T }

func (s *Stack[T]) Push(x T) { s.items = append(s.items, x) }
func (s *Stack[T]) Pop() (T, bool) {
	var zero T
	if len(s.items) == 0 {
		return zero, false
	}
	x := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return x, true
}

func main() {
	fmt.Println(Map([]string{"a", "bbb"}, func(s string) int { return len(s) }))
	fmt.Println(Sum([]float64{0.5, 2}), Largest("go", "py"))

	var s Stack[int] // the zero value is ready to use
	s.Push(1)
	fmt.Println(s.Pop())
	fmt.Println(s.Pop())
}
