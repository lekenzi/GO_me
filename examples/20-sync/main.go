package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Ledger struct {
	mu     sync.Mutex // guards the fields below it
	tokens map[string]int
}

func NewLedger() *Ledger { return &Ledger{tokens: map[string]int{}} }

func (l *Ledger) Add(tenant string, n int) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.tokens[tenant] += n
}

func (l *Ledger) Get(tenant string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.tokens[tenant]
}

func main() {
	l := NewLedger()
	var calls atomic.Int64 // for a single counter, skip the mutex

	var wg sync.WaitGroup
	for range 1000 {
		wg.Go(func() {
			l.Add("acme", 2)
			calls.Add(1)
		})
	}
	wg.Wait()
	fmt.Println(l.Get("acme"), calls.Load())
}
