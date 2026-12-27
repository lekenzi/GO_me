package main

import (
	"errors"
	"fmt"
)

func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}

func counter() func() int {
	n := 0
	return func() int { // captures n itself, not a copy
		n++
		return n
	}
}

func work() {
	fmt.Println("open")
	defer fmt.Println("close") // runs when work returns, whatever the path

	for i := range 3 {
		defer fmt.Println("deferred", i) // i is evaluated now, the call runs later
	}
	fmt.Println("working")
}

func main() {
	if _, err := divide(1, 0); err != nil {
		fmt.Println("error:", err)
	}
	next := counter()
	next()
	fmt.Println(next())
	work()
}
