package main

import (
	"fmt"
	"maps"
	"slices"
)

func main() {
	tokens := map[string]int{"alice": 120, "bob": 0}

	fmt.Println(tokens["nobody"]) // 0, no KeyError

	v, ok := tokens["bob"] // ok tells "present and zero" from "missing"
	fmt.Println(v, ok)
	_, ok = tokens["nobody"]
	fmt.Println(ok)

	tokens["carol"] += 40 // zero value makes counting easy
	delete(tokens, "bob")

	// Iteration order is random on purpose, so sort when order matters.
	for _, k := range slices.Sorted(maps.Keys(tokens)) {
		fmt.Println(k, tokens[k])
	}

	seen := map[string]struct{}{} // the usual set: struct{} takes no space
	seen["x"] = struct{}{}
	fmt.Println(len(seen))
}
