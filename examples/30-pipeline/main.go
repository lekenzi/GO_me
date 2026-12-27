package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// stage runs f on every item with n workers. Each stage owns and closes its output.
func stage[In, Out any](ctx context.Context, n int, in <-chan In, f func(In) Out) <-chan Out {
	out := make(chan Out)
	var wg sync.WaitGroup
	for range n {
		wg.Go(func() {
			for v := range in {
				select {
				case out <- f(v):
				case <-ctx.Done(): // nobody is reading any more
					return
				}
			}
		})
	}
	go func() { wg.Wait(); close(out) }()
	return out
}

func source[T any](ctx context.Context, items ...T) <-chan T {
	out := make(chan T)
	go func() {
		defer close(out)
		for _, it := range items {
			select {
			case out <- it:
			case <-ctx.Done():
				return
			}
		}
	}()
	return out
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // leaving early still stops every stage

	docs := source(ctx, "go is small", "channels carry values", "select waits")
	words := stage(ctx, 1, docs, strings.Fields)                          // cheap: one worker
	sizes := stage(ctx, 3, words, func(w []string) int { return len(w) }) // slow in real life: three

	total := 0
	for n := range sizes {
		total += n
	}
	fmt.Println("words:", total)
}
