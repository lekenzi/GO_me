package main

import (
	"fmt"
	"strings"
)

func main() {
	s := "naïve"
	fmt.Println(len(s))         // bytes, not characters
	fmt.Println(len([]rune(s))) // code points
	fmt.Println(s[2])           // one byte, a uint8

	for i, r := range s { // i is a byte offset, r is a rune
		fmt.Printf("%d:%c ", i, r)
	}
	fmt.Println()

	var b strings.Builder // like io.StringIO or std::ostringstream
	for i := range 3 {
		fmt.Fprintf(&b, "tok%d ", i)
	}
	fmt.Println(strings.TrimSpace(b.String()))
}
