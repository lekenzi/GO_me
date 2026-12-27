package main

import (
	"errors"
	"fmt"
)

var ErrNotFound = errors.New("not found") // sentinel: "which kind"

type RateLimited struct{ RetryAfter int } // typed: carries data

func (e *RateLimited) Error() string {
	return fmt.Sprintf("rate limited, retry in %ds", e.RetryAfter)
}

func fetch(id string) (string, error) {
	switch id {
	case "missing":
		return "", ErrNotFound
	case "busy":
		return "", &RateLimited{RetryAfter: 3}
	}
	return "job " + id, nil
}

func load(id string) (string, error) {
	job, err := fetch(id)
	if err != nil {
		return "", fmt.Errorf("load %q: %w", id, err) // %w wraps
	}
	return job, nil
}

func main() {
	for _, id := range []string{"7", "missing", "busy"} {
		job, err := load(id)
		if errors.Is(err, ErrNotFound) {
			fmt.Println("404 |", err)
		} else if rl, ok := errors.AsType[*RateLimited](err); ok {
			fmt.Println("429 |", err, "| wait", rl.RetryAfter)
		} else if err != nil {
			fmt.Println("500 |", err)
		} else {
			fmt.Println("200 |", job)
		}
	}
}
