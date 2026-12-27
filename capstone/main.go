// Command capstone serves the fan-out gateway with a fake LLM behind it.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/lekenzi/GO_me/capstone/fanout"
)

// fakeLLM is slow and fails one call in five, like the real thing on a bad day.
type fakeLLM struct{}

func (fakeLLM) Complete(ctx context.Context, prompt string) (string, error) {
	select {
	case <-time.After(time.Duration(200+rand.IntN(400)) * time.Millisecond):
	case <-ctx.Done():
		return "", ctx.Err()
	}
	if rand.IntN(5) == 0 {
		return "", fanout.ErrTransient
	}
	return fmt.Sprintf("summary of %q", prompt), nil
}

func main() {
	if err := run(); err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}

func run() error {
	// ctx is cancelled on Ctrl-C or SIGTERM (what ECS and Kubernetes send).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	srv := &http.Server{
		Addr: "localhost:8080",
		Handler: fanout.Handler(&fanout.Runner{
			Provider:    fakeLLM{},
			Limit:       8,
			Timeout:     2 * time.Second,
			MaxAttempts: 3,
			Backoff:     100 * time.Millisecond,
		}),
		ReadHeaderTimeout: 5 * time.Second,
	}

	failed := make(chan error, 1)
	go func() { failed <- srv.ListenAndServe() }()
	slog.Info("listening", "addr", srv.Addr)

	select {
	case err := <-failed: // for example, the port is taken
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down, finishing open requests")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}
