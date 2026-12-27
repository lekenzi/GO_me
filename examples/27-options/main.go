package main

import (
	"errors"
	"fmt"
	"time"
)

type Client struct {
	baseURL string
	timeout time.Duration
	retries int
}

type Option func(*Client) error

func WithTimeout(d time.Duration) Option {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("timeout must be positive")
		}
		c.timeout = d
		return nil
	}
}

func WithRetries(n int) Option {
	return func(c *Client) error { c.retries = n; return nil }
}

// Required things are parameters. Optional things are Options.
func NewClient(baseURL string, opts ...Option) (*Client, error) {
	c := &Client{baseURL: baseURL, timeout: 30 * time.Second, retries: 2} // defaults
	for _, opt := range opts {
		if err := opt(c); err != nil {
			return nil, fmt.Errorf("new client: %w", err)
		}
	}
	return c, nil
}

func main() {
	c, _ := NewClient("http://llm")
	fmt.Println(c.timeout, c.retries)

	c, _ = NewClient("http://llm", WithTimeout(5*time.Second), WithRetries(0))
	fmt.Println(c.timeout, c.retries) // an explicit 0 is kept, not mistaken for "unset"

	_, err := NewClient("http://llm", WithTimeout(-1))
	fmt.Println(err)
}
