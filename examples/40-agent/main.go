package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"
)

type ToolCall struct {
	ID, Name string
	Args     json.RawMessage // left as raw bytes until we know which tool it is for
}

type Message struct {
	Role, Text string
	Calls      []ToolCall // set when the model wants tools
	CallID     string     // set on a tool's answer
}

type Model interface {
	Next(ctx context.Context, history []Message) (Message, error)
}

type Tool struct {
	Name, Description string
	Run               func(ctx context.Context, args json.RawMessage) (string, error)
}

// NewTool turns a typed function into a Tool. Generics hide the JSON.
func NewTool[A any](name, desc string, f func(context.Context, A) (string, error)) Tool {
	return Tool{name, desc, func(ctx context.Context, raw json.RawMessage) (string, error) {
		var a A
		if err := json.Unmarshal(raw, &a); err != nil {
			return "", fmt.Errorf("bad arguments: %w", err)
		}
		return f(ctx, a)
	}}
}

var ErrTooManySteps = errors.New("agent: step limit reached")

type Agent struct {
	Model       Model
	Tools       map[string]Tool
	MaxSteps    int
	ToolTimeout time.Duration
}

func (a *Agent) Run(ctx context.Context, task string) (string, error) {
	history := []Message{{Role: "user", Text: task}}
	for range a.MaxSteps {
		reply, err := a.Model.Next(ctx, history)
		if err != nil {
			return "", fmt.Errorf("agent: model: %w", err)
		}
		history = append(history, reply)
		if len(reply.Calls) == 0 {
			return reply.Text, nil // no tools wanted: this is the answer
		}
		results := make([]Message, len(reply.Calls))
		var wg sync.WaitGroup
		for i, call := range reply.Calls { // tools asked for together run together
			wg.Go(func() {
				results[i] = Message{Role: "tool", CallID: call.ID, Text: a.runTool(ctx, call)}
			})
		}
		wg.Wait()
		history = append(history, results...)
	}
	return "", ErrTooManySteps
}

// runTool never fails: a problem goes back to the model as text, so it can adapt.
func (a *Agent) runTool(ctx context.Context, call ToolCall) (out string) {
	defer func() { // this runs in its own goroutine, so a panic would end the process
		if r := recover(); r != nil {
			out = fmt.Sprint("error: tool crashed: ", r)
		}
	}()
	t, ok := a.Tools[call.Name]
	if !ok {
		return "error: no tool named " + call.Name
	}
	ctx, cancel := context.WithTimeout(ctx, a.ToolTimeout)
	defer cancel()
	res, err := t.Run(ctx, call.Args)
	if err != nil {
		return "error: " + err.Error()
	}
	return res
}

// scripted is a fake model. Real ones choose; this one makes the loop testable.
type scripted struct{ replies []Message }

func (s *scripted) Next(_ context.Context, h []Message) (Message, error) {
	for _, m := range h {
		if m.Role == "tool" {
			fmt.Printf("  model sees %s -> %s\n", m.CallID, m.Text)
		}
	}
	r := s.replies[0]
	if len(s.replies) > 1 {
		s.replies = s.replies[1:]
	}
	return r, nil
}

func main() {
	type stockArgs struct {
		SKU string `json:"sku"`
	}
	stock := NewTool("stock", "Units in stock for a SKU", func(_ context.Context, a stockArgs) (string, error) {
		if !strings.HasPrefix(a.SKU, "P-") {
			return "", fmt.Errorf("unknown sku %q", a.SKU)
		}
		return "12 units", nil
	})
	tools := map[string]Tool{stock.Name: stock}
	wantStock := Message{Role: "assistant", Calls: []ToolCall{
		{"c1", "stock", json.RawMessage(`{"sku":"P-7"}`)},
		{"c2", "stock", json.RawMessage(`{"sku":"oops"}`)},
	}}

	a := &Agent{Tools: tools, MaxSteps: 3, ToolTimeout: time.Second,
		Model: &scripted{[]Message{wantStock, {Role: "assistant", Text: "P-7 has 12 units."}}}}
	fmt.Println(a.Run(context.Background(), "How many P-7 are left?"))

	loop := Message{Calls: []ToolCall{{"c9", "delete_everything", nil}}}
	a.Model, a.MaxSteps = &scripted{[]Message{loop}}, 2
	fmt.Println(a.Run(context.Background(), "loop forever"))
}
