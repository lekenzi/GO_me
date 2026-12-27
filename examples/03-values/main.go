package main

import "fmt"

type Status int

const (
	Queued  Status = iota // 0
	Running               // 1
	Done                  // 2
)

func main() {
	var n int
	var s string
	var ok bool
	var p *int
	var xs []int
	fmt.Printf("%d %q %t %v %v\n", n, s, ok, p, xs == nil)

	count := 3                // declare and infer
	count, name := 4, "relay" // := needs one new name on the left; count is reused
	fmt.Println(count, name)

	var f float64 = 2.5
	fmt.Println(float64(count) * f) // count * f does not compile

	fmt.Println(7/2, -7/2, -7%3) // integer division truncates toward zero
	fmt.Println(Queued, Running, Done)
}
