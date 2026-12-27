package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

var inFlight, peak atomic.Int64

func embed(id int) int {
	now := inFlight.Add(1)
	for old := peak.Load(); now > old && !peak.CompareAndSwap(old, now); old = peak.Load() {
	}
	time.Sleep(5 * time.Millisecond)
	inFlight.Add(-1)
	return id * 10
}

func main() {
	const workers = 3
	jobs := make(chan int)
	results := make(chan int)

	var wg sync.WaitGroup
	for range workers { // 1. a fixed number of workers share one channel
		wg.Go(func() {
			for id := range jobs {
				results <- embed(id)
			}
		})
	}

	go func() { // 2. feed the jobs, then say there are no more
		for id := range 12 {
			jobs <- id
		}
		close(jobs)
	}()

	go func() { // 3. when every worker has finished, close results
		wg.Wait()
		close(results)
	}()

	sum := 0
	for r := range results { // 4. collect until results closes
		sum += r
	}
	fmt.Println("sum", sum, "peak", peak.Load())
}
