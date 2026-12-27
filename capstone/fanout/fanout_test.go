package fanout

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// fake is a hand-written test double. No mocking library needed.
type fake struct {
	mu       sync.Mutex
	inFlight int
	peak     int
	calls    int
	fn       func(ctx context.Context, call int, prompt string) (string, error)
}

func (f *fake) Complete(ctx context.Context, prompt string) (string, error) {
	f.mu.Lock()
	f.calls++
	call := f.calls
	f.inFlight++
	f.peak = max(f.peak, f.inFlight)
	f.mu.Unlock()
	defer func() {
		f.mu.Lock()
		f.inFlight--
		f.mu.Unlock()
	}()
	return f.fn(ctx, call, prompt)
}

func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-time.After(d):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func newRunner(p Provider) *Runner {
	return &Runner{Provider: p, Limit: 2, Timeout: time.Second, MaxAttempts: 3, Backoff: 100 * time.Millisecond}
}

// Inside synctest.Test the clock is fake: sleeps finish instantly and
// durations are exact.
func TestRunKeepsOrderAndLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fake{fn: func(ctx context.Context, _ int, p string) (string, error) {
			return strings.ToUpper(p), sleep(ctx, 500*time.Millisecond)
		}}
		start := time.Now()
		got := newRunner(f).Run(t.Context(), []string{"a", "b", "c", "d"})

		for i, want := range []string{"A", "B", "C", "D"} {
			if got[i].Output != want {
				t.Errorf("result %d = %+v, want %q", i, got[i], want)
			}
		}
		if f.peak != 2 {
			t.Errorf("peak in flight = %d, want 2", f.peak)
		}
		if d := time.Since(start); d != time.Second { // 4 calls, 2 at a time
			t.Errorf("took %v, want 1s", d)
		}
	})
}

func TestRetries(t *testing.T) {
	boom := errors.New("bad prompt")
	tests := []struct {
		name     string
		fn       func(ctx context.Context, call int, p string) (string, error)
		attempts int
		ok       bool
	}{
		{"transient then ok", func(_ context.Context, call int, _ string) (string, error) {
			if call < 3 {
				return "", ErrTransient
			}
			return "ok", nil
		}, 3, true},
		{"permanent is not retried", func(context.Context, int, string) (string, error) {
			return "", boom
		}, 1, false},
		{"timeouts are retried, then given up", func(ctx context.Context, _ int, _ string) (string, error) {
			return "", sleep(ctx, time.Hour)
		}, 3, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				got := newRunner(&fake{fn: tt.fn}).Run(t.Context(), []string{"p"})[0]
				if got.Attempts != tt.attempts || (got.Error == "") != tt.ok {
					t.Errorf("got %+v, want attempts=%d ok=%t", got, tt.attempts, tt.ok)
				}
			})
		})
	}
}

func TestCancelStopsEverything(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		f := &fake{fn: func(ctx context.Context, _ int, _ string) (string, error) {
			return "", sleep(ctx, time.Hour)
		}}
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		defer cancel()
		start := time.Now()
		for _, r := range newRunner(f).Run(ctx, []string{"a", "b", "c"}) {
			if r.Error == "" {
				t.Errorf("want an error, got %+v", r)
			}
		}
		if d := time.Since(start); d != 200*time.Millisecond {
			t.Errorf("stopped after %v, want 200ms", d)
		}
	})
}

func TestHandler(t *testing.T) {
	h := Handler(newRunner(&fake{fn: func(_ context.Context, _ int, p string) (string, error) {
		return p + "!", nil
	}}))
	tests := []struct {
		name, body string
		status     int
		contains   string
	}{
		{"ok", `{"prompts":["hi"]}`, 200, `"output":"hi!"`},
		{"empty", `{"prompts":[]}`, 422, "1 to 100"},
		{"unknown field", `{"promts":["hi"]}`, 400, "promts"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/batch", strings.NewReader(tt.body)))
			if rec.Code != tt.status || !strings.Contains(rec.Body.String(), tt.contains) {
				t.Errorf("got %d %s", rec.Code, rec.Body)
			}
		})
	}
}
