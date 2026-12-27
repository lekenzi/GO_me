package main

import (
	"fmt"
	"strconv"
)

func classify(code int) string {
	switch { // no operand: a cleaner if/else-if chain
	case code >= 500:
		return "retry"
	case code == 429:
		return "back off"
	case code >= 400:
		return "give up"
	default:
		return "ok"
	}
}

func main() {
	for i := 0; i < 2; i++ { // C style
		fmt.Print(i, " ")
	}
	for i := range 2 { // Python style
		fmt.Print(i, " ")
	}
	n := 8
	for n > 1 { // this is "while"
		n /= 2
	}
	fmt.Println(n)

	// The variable declared in the if lives only inside the if/else.
	if v, err := strconv.Atoi("42x"); err != nil {
		fmt.Println("bad:", err)
	} else {
		fmt.Println(v)
	}

	for _, c := range []int{200, 429, 404, 503} {
		fmt.Print(classify(c), "; ")
	}
	fmt.Println()
}
