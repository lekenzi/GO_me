package backoff

import (
	"testing"
	"time"
)

func TestDelay(t *testing.T) {
	tests := []struct {
		name    string
		attempt int
		want    time.Duration
	}{
		{"first try waits base", 0, 1 * time.Second},
		{"doubles", 2, 4 * time.Second},
		{"is capped", 10, 30 * time.Second},
		{"does not overflow", 500, 30 * time.Second},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Delay(tt.attempt, time.Second, 30*time.Second)
			if got != tt.want {
				t.Errorf("Delay(%d) = %v, want %v", tt.attempt, got, tt.want)
			}
		})
	}
}

func BenchmarkDelay(b *testing.B) {
	for b.Loop() {
		Delay(10, time.Second, 30*time.Second)
	}
}
