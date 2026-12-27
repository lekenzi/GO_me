package main

import (
	"fmt"
	"sync"
	"time"
)

func call(prompt string) string {
	time.Sleep(100 * time.Millisecond) // pretend this is a network call
	return "done " + prompt
}

func main() {
	prompts := []string{"a", "b", "c", "d"}
	results := make([]string, len(prompts))

	start := time.Now()
	var wg sync.WaitGroup
	for i, p := range prompts {
		wg.Go(func() { // starts a goroutine and tracks it
			results[i] = call(p) // each goroutine owns one slot: no lock needed
		})
	}
	wg.Wait()

	fmt.Println(results)
	fmt.Println("under 200ms:", time.Since(start) < 200*time.Millisecond)
}
