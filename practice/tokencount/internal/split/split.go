// Package split breaks text into words.
package split

import "strings"

// Words splits on any white space.
func Words(text string) []string { return strings.Fields(text) }
