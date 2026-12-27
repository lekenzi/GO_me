// Package tokencount estimates how many LLM tokens a text will use.
//
// The estimate is rough. Use the model's own tokenizer for billing.
package tokencount

import "github.com/lekenzi/tokencount/internal/split"

// Estimate returns about 4 tokens for every 3 words, rounded up.
func Estimate(text string) int {
	words := len(split.Words(text))
	return (words*4 + 2) / 3
}
