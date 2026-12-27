package main

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// ProviderFunc lets a plain function be a Provider, as http.HandlerFunc does.
type ProviderFunc func(ctx context.Context, prompt string) (string, error)

func (f ProviderFunc) Complete(ctx context.Context, p string) (string, error) { return f(ctx, p) }

// A decorator takes a Provider and returns a Provider.
func Retry(next Provider, attempts int) Provider {
	return ProviderFunc(func(ctx context.Context, p string) (out string, err error) {
		for range attempts {
			if out, err = next.Complete(ctx, p); err == nil || ctx.Err() != nil {
				return out, err
			}
			fmt.Println("  retrying after:", err)
		}
		return "", fmt.Errorf("gave up after %d attempts: %w", attempts, err)
	})
}

type cache struct { // a decorator with state is a struct
	next Provider
	mu   sync.Mutex
	seen map[string]string
}

func Cache(next Provider) Provider { return &cache{next: next, seen: map[string]string{}} }

func (c *cache) Complete(ctx context.Context, p string) (string, error) {
	c.mu.Lock()
	out, ok := c.seen[p]
	c.mu.Unlock() // released before the slow call, on purpose
	if ok {
		fmt.Println("  cache hit")
		return out, nil
	}
	out, err := c.next.Complete(ctx, p)
	if err == nil {
		c.mu.Lock()
		c.seen[p] = out
		c.mu.Unlock()
	}
	return out, err
}

func main() {
	calls := 0
	flaky := ProviderFunc(func(_ context.Context, p string) (string, error) {
		calls++
		if calls == 1 {
			return "", errors.New("503")
		}
		return "answer to " + p, nil
	})

	var p Provider = Cache(Retry(flaky, 3)) // reads outside in: cache first, then retry
	for range 2 {
		out, err := p.Complete(context.Background(), "q1")
		fmt.Println(out, err)
	}
	fmt.Println("provider calls:", calls)
}
