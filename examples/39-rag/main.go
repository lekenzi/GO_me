package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

type Chunk struct {
	ID, Tenant, Text string
}

type Hit struct {
	Chunk
	Score float64
}

type Retriever interface {
	Search(ctx context.Context, tenant, query string, k int) ([]Hit, error)
}

type LLM interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

type RAG struct {
	Retrievers []Retriever // for example vectors and keywords
	LLM        LLM
	K          int
	MinScore   float64
}

var ErrNoContext = errors.New("nothing relevant found")

func (r *RAG) Answer(ctx context.Context, tenant, q string) (string, []string, error) {
	lists := make([][]Hit, len(r.Retrievers))
	errs := make([]error, len(r.Retrievers))
	var wg sync.WaitGroup
	for i, ret := range r.Retrievers { // query every retriever at once
		wg.Go(func() { lists[i], errs[i] = ret.Search(ctx, tenant, q, r.K*2) })
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return "", nil, fmt.Errorf("retrieve: %w", err)
	}

	hits := fuse(lists, r.MinScore, r.K)
	if len(hits) == 0 {
		return "", nil, ErrNoContext // refuse here; do not let the model guess
	}
	var b strings.Builder
	b.WriteString("Answer only from the sources. Cite them like [id]. If they do not say, say so.\n")
	ids := make([]string, len(hits))
	for i, h := range hits {
		ids[i] = h.ID
		fmt.Fprintf(&b, "[%s] %s\n", h.ID, h.Text)
	}
	fmt.Fprintf(&b, "Question: %s", q)
	out, err := r.LLM.Complete(ctx, b.String())
	return out, ids, err
}

// fuse is reciprocal rank fusion: it merges rankings whose scores do not compare.
func fuse(lists [][]Hit, minScore float64, k int) []Hit {
	score, byID := map[string]float64{}, map[string]Chunk{}
	for _, list := range lists {
		for rank, h := range list {
			if h.Score >= minScore {
				score[h.ID] += 1 / float64(60+rank+1)
				byID[h.ID] = h.Chunk
			}
		}
	}
	out := make([]Hit, 0, len(score))
	for id, s := range score {
		out = append(out, Hit{byID[id], s})
	}
	slices.SortFunc(out, func(a, b Hit) int { // break ties by ID: map order is random
		return cmp.Or(cmp.Compare(b.Score, a.Score), cmp.Compare(a.ID, b.ID))
	})
	return out[:min(k, len(out))]
}

// wordMatch is a small in-memory retriever: the share of query words it finds.
type wordMatch []Chunk

func (w wordMatch) Search(_ context.Context, tenant, q string, k int) ([]Hit, error) {
	var hits []Hit
	words := strings.Fields(strings.ToLower(q))
	for _, c := range w {
		if c.Tenant != tenant { // filter inside the search, never after it
			continue
		}
		n := 0
		for _, word := range words {
			if strings.Contains(strings.ToLower(c.Text), word) {
				n++
			}
		}
		hits = append(hits, Hit{c, float64(n) / float64(len(words))})
	}
	slices.SortStableFunc(hits, func(a, b Hit) int { return cmp.Compare(b.Score, a.Score) })
	return hits[:min(k, len(hits))], nil
}

type fakeLLM struct{}

func (fakeLLM) Complete(_ context.Context, p string) (string, error) {
	return fmt.Sprintf("(model saw %d sources)", strings.Count(p, "\n[")), nil
}

func main() {
	docs := wordMatch{
		{"d1", "acme", "Refunds take 5 days"},
		{"d2", "acme", "Refunds need a receipt"},
		{"d3", "acme", "The office is in Bengaluru"},
		{"d4", "other", "Refunds are never given"},
	}
	r := &RAG{Retrievers: []Retriever{docs, docs}, LLM: fakeLLM{}, K: 2, MinScore: 0.3}
	for _, q := range []string{"refunds receipt", "quantum gravity"} {
		fmt.Println(r.Answer(context.Background(), "acme", q))
	}
}
