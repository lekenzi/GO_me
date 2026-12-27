package main

import (
	"fmt"
	"slices"
)

func main() {
	a := []int{1, 2, 3, 4, 5}
	b := a[1:3] // shares memory with a
	fmt.Println(b, len(b), cap(b))

	b[0] = 99
	fmt.Println(a) // a changed

	b = append(b, 77) // b has spare capacity, so this overwrites a[3]
	fmt.Println(a)

	c := slices.Clone(a[1:3]) // independent copy
	c[0] = -1
	fmt.Println(a[1], c[0])

	var grown []int
	last := -1
	for i := range 10 {
		grown = append(grown, i)
		if cap(grown) != last {
			last = cap(grown)
			fmt.Print("cap=", last, " ")
		}
	}
	fmt.Println()
}
