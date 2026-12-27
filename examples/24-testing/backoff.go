// Package backoff shows what a small tested package looks like.
package backoff

import "time"

// Delay returns the wait before the given retry attempt (starting at 0):
// base doubled each attempt, never more than limit.
func Delay(attempt int, base, limit time.Duration) time.Duration {
	d := base
	for range attempt {
		d *= 2
		if d >= limit {
			return limit
		}
	}
	return min(d, limit)
}
