package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"iter"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"
)

type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Client struct {
	BaseURL, APIKey, Model string
	HTTP                   *http.Client
}

type APIError struct {
	Status int
	Body   string
}

func (e *APIError) Error() string   { return fmt.Sprintf("llm api: %d: %s", e.Status, e.Body) }
func (e *APIError) Retryable() bool { return e.Status == 429 || e.Status >= 500 }

func (c *Client) post(ctx context.Context, msgs []Message, stream bool) (*http.Response, error) {
	body, err := json.Marshal(map[string]any{"model": c.Model, "messages": msgs, "stream": stream})
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.BaseURL+"/chat/completions", bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.APIKey)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("llm api: %w", err)
	}
	if resp.StatusCode != http.StatusOK { // Do returns no error for a 429 or a 500
		defer resp.Body.Close()
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return nil, &APIError{resp.StatusCode, strings.TrimSpace(string(b))}
	}
	return resp, nil
}

func (c *Client) Complete(ctx context.Context, msgs []Message) (string, error) {
	resp, err := c.post(ctx, msgs, false)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	var out struct {
		Choices []struct{ Message Message }
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("llm api: decode: %w", err)
	}
	if len(out.Choices) == 0 {
		return "", fmt.Errorf("llm api: no choices")
	}
	return out.Choices[0].Message.Content, nil
}

// Stream returns an iterator, so callers can use a plain for-range loop.
func (c *Client) Stream(ctx context.Context, msgs []Message) iter.Seq2[string, error] {
	return func(yield func(string, error) bool) {
		resp, err := c.post(ctx, msgs, true)
		if err != nil {
			yield("", err)
			return
		}
		defer resp.Body.Close() // also runs when the caller breaks out
		sc := bufio.NewScanner(resp.Body)
		for sc.Scan() {
			data, ok := strings.CutPrefix(sc.Text(), "data: ")
			if !ok {
				continue // blank line between events
			}
			if data == "[DONE]" {
				return
			}
			var ev struct {
				Choices []struct{ Delta Message }
			}
			if err := json.Unmarshal([]byte(data), &ev); err != nil {
				yield("", err)
				return
			}
			if len(ev.Choices) > 0 && !yield(ev.Choices[0].Delta.Content, nil) {
				return // the caller stopped
			}
		}
		if err := sc.Err(); err != nil {
			yield("", err)
		}
	}
}

func main() {
	fake := httptest.NewServer(http.HandlerFunc(fakeAPI))
	defer fake.Close()
	c := &Client{BaseURL: fake.URL, APIKey: "test", Model: "fake-1", HTTP: &http.Client{Timeout: 30 * time.Second}}
	ctx := context.Background()

	fmt.Println(c.Complete(ctx, []Message{{"user", "hi"}}))
	for tok, err := range c.Stream(ctx, []Message{{"user", "hi"}}) {
		if err != nil {
			fmt.Println(err)
			break
		}
		fmt.Print(tok, "|")
	}
	fmt.Println()
	_, err := c.Complete(ctx, []Message{{"user", "overload"}})
	fmt.Println(err)
}

// fakeAPI answers in the widely copied "chat completions" format.
func fakeAPI(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Messages []Message
		Stream   bool
	}
	_ = json.NewDecoder(r.Body).Decode(&req)
	switch {
	case req.Messages[0].Content == "overload":
		http.Error(w, "slow down", http.StatusTooManyRequests)
	case req.Stream:
		for _, t := range []string{"Hel", "lo", "!"} {
			fmt.Fprintf(w, "data: {\"choices\":[{\"delta\":{\"content\":%q}}]}\n\n", t)
		}
		fmt.Fprint(w, "data: [DONE]\n\n")
	default:
		fmt.Fprint(w, `{"choices":[{"message":{"role":"assistant","content":"Hello!"}}]}`)
	}
}
