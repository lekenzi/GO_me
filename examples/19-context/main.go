package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func callLLM(ctx context.Context, latency time.Duration) (string, error) {
	select {
	case <-time.After(latency):
		return "tokens", nil
	case <-ctx.Done(): // cancelled or past the deadline
		return "", fmt.Errorf("llm call: %w", ctx.Err())
	}
}

func handle(ctx context.Context, latency time.Duration) {
	ctx, cancel := context.WithTimeout(ctx, 50*time.Millisecond)
	defer cancel() // always: frees the timer even on success

	out, err := callLLM(ctx, latency)
	switch {
	case errors.Is(err, context.DeadlineExceeded):
		fmt.Println("504:", err)
	case errors.Is(err, context.Canceled):
		fmt.Println("client left:", err)
	default:
		fmt.Println("200:", out)
	}
}

func main() {
	root := context.Background()
	handle(root, 5*time.Millisecond)
	handle(root, 500*time.Millisecond)

	parent, cancel := context.WithCancel(root)
	cancel() // cancelling a parent cancels every child
	handle(parent, 500*time.Millisecond)
}
