package tokencount_test // outside the package: sees only what users see

import (
	"fmt"
	"testing"

	"github.com/lekenzi/tokencount"
)

func TestEstimate(t *testing.T) {
	for text, want := range map[string]int{"": 0, "one": 2, "one two three": 4} {
		if got := tokencount.Estimate(text); got != want {
			t.Errorf("Estimate(%q) = %d, want %d", text, got, want)
		}
	}
}

// Examples are shown in the docs, and go test checks their output.
func ExampleEstimate() {
	fmt.Println(tokencount.Estimate("how many tokens is this"))
	// Output: 7
}
