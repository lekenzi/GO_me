package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// ---- core: plain Go. No HTTP, no SQL, no vendor SDK. ----

type Note struct{ ID, Text, Summary string }

var ErrNotFound = errors.New("note not found")

type Store interface { // a port the core owns
	Get(ctx context.Context, id string) (Note, error)
	Save(ctx context.Context, n Note) error
}

type Summariser interface { // another port
	Summarise(ctx context.Context, text string) (string, error)
}

type Service struct { // depends on ports only
	store Store
	llm   Summariser
}

func NewService(s Store, l Summariser) *Service { return &Service{store: s, llm: l} }

func (s *Service) Summarise(ctx context.Context, id string) (Note, error) {
	n, err := s.store.Get(ctx, id)
	if err != nil {
		return Note{}, fmt.Errorf("summarise %q: %w", id, err)
	}
	if n.Summary, err = s.llm.Summarise(ctx, n.Text); err != nil {
		return Note{}, fmt.Errorf("summarise %q: %w", id, err)
	}
	return n, s.store.Save(ctx, n)
}

// ---- adapters: the replaceable outside ----

type memStore map[string]Note

func (m memStore) Get(_ context.Context, id string) (Note, error) {
	n, ok := m[id]
	if !ok {
		return Note{}, ErrNotFound // translate "no rows" into the core's words
	}
	return n, nil
}
func (m memStore) Save(_ context.Context, n Note) error { m[n.ID] = n; return nil }

// vendorSDK stands for a client whose API you do not control.
type vendorSDK struct{}

func (vendorSDK) CreateChat(model string, msgs []string) []string {
	return []string{"[" + model + "] " + strings.Fields(msgs[0])[0] + "..."}
}

type vendorAdapter struct { // the Adapter pattern: their API in, our port out
	sdk   vendorSDK
	model string
}

func (a vendorAdapter) Summarise(_ context.Context, text string) (string, error) {
	out := a.sdk.CreateChat(a.model, []string{text})
	if len(out) == 0 {
		return "", errors.New("empty response")
	}
	return out[0], nil
}

func main() { // the only place that knows every concrete type
	store := memStore{"n1": {ID: "n1", Text: "Leases stop zombie workers"}}
	svc := NewService(store, vendorAdapter{model: "small"})

	n, err := svc.Summarise(context.Background(), "n1")
	fmt.Println(n.Summary, err)

	_, err = svc.Summarise(context.Background(), "nope")
	fmt.Println(err, "|", errors.Is(err, ErrNotFound))
}
