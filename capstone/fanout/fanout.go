// Package fanout sends many prompts to one LLM provider with a concurrency
// limit, a timeout per attempt, and retries for errors worth retrying.
package fanout

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Provider is the only thing this package needs from an LLM client.
type Provider interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// ErrTransient marks a failure that may succeed on a second try.
var ErrTransient = errors.New("transient provider error")

type Result struct {
	Output   string `json:"output,omitempty"`
	Error    string `json:"error,omitempty"`
	Attempts int    `json:"attempts"`
}

type Runner struct {
	Provider    Provider
	Limit       int           // max calls in flight
	Timeout     time.Duration // per attempt
	MaxAttempts int
	Backoff     time.Duration // wait before the second attempt; doubles after that
}

// Run returns one Result per prompt, in the same order as prompts.
// One failed prompt does not stop the others; cancelling ctx stops them all.
func (r *Runner) Run(ctx context.Context, prompts []string) []Result {
	results := make([]Result, len(prompts))
	slots := make(chan struct{}, r.Limit) // a counting semaphore

	var wg sync.WaitGroup
	for i, p := range prompts {
		wg.Go(func() {
			select {
			case slots <- struct{}{}: // take a slot
				defer func() { <-slots }() // give it back
			case <-ctx.Done():
				results[i] = Result{Error: ctx.Err().Error()}
				return
			}
			results[i] = r.one(ctx, p)
		})
	}
	wg.Wait()
	return results
}

func (r *Runner) one(ctx context.Context, prompt string) Result {
	wait := r.Backoff
	for attempt := 1; ; attempt++ {
		out, err := r.attempt(ctx, prompt)
		if err == nil {
			return Result{Output: out, Attempts: attempt}
		}
		if attempt >= r.MaxAttempts || !retryable(ctx, err) {
			err = fmt.Errorf("after %d attempt(s): %w", attempt, err)
			return Result{Error: err.Error(), Attempts: attempt}
		}
		select {
		case <-time.After(wait):
			wait *= 2
		case <-ctx.Done():
			return Result{Error: ctx.Err().Error(), Attempts: attempt}
		}
	}
}

func (r *Runner) attempt(ctx context.Context, prompt string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, r.Timeout)
	defer cancel()
	return r.Provider.Complete(ctx, prompt)
}

func retryable(parent context.Context, err error) bool {
	if parent.Err() != nil { // the caller gave up, so should we
		return false
	}
	return errors.Is(err, ErrTransient) || errors.Is(err, context.DeadlineExceeded)
}
