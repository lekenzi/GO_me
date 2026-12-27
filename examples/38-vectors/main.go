package main

import (
	"cmp"
	"fmt"
	"hash/fnv"
	"math"
	"slices"
	"strings"
)

// chunk splits text into windows of size words that overlap by overlap words.
func chunk(text string, size, overlap int) []string {
	words := strings.Fields(text)
	var out []string
	for start := 0; start < len(words); start += size - overlap {
		end := min(start+size, len(words))
		out = append(out, strings.Join(words[start:end], " "))
		if end == len(words) {
			break
		}
	}
	return out
}

// embed is a TOY: it hashes words into buckets, so it matches words, not
// meaning. A real one calls an embedding model and returns the same type.
func embed(text string) []float32 {
	v := make([]float32, 512)
	for _, w := range strings.Fields(strings.ToLower(text)) {
		h := fnv.New32a()
		h.Write([]byte(strings.Trim(w, ".,?!")))
		v[h.Sum32()%512]++
	}
	var norm float64
	for _, x := range v {
		norm += float64(x * x)
	}
	if norm == 0 {
		return v
	}
	for i := range v {
		v[i] /= float32(math.Sqrt(norm)) // unit length, so dot product == cosine
	}
	return v
}

func dot(a, b []float32) (s float32) {
	for i := range a {
		s += a[i] * b[i]
	}
	return s
}

type Hit struct {
	Text  string
	Score float32
}

type Index struct {
	texts []string
	vecs  [][]float32
}

func (ix *Index) Add(text string) {
	ix.texts = append(ix.texts, text)
	ix.vecs = append(ix.vecs, embed(text))
}

func (ix *Index) Search(q string, k int) []Hit { // exact search: compare with everything
	qv := embed(q)
	hits := make([]Hit, len(ix.vecs))
	for i, v := range ix.vecs {
		hits[i] = Hit{ix.texts[i], dot(qv, v)}
	}
	slices.SortFunc(hits, func(a, b Hit) int { return cmp.Compare(b.Score, a.Score) })
	return hits[:min(k, len(hits))]
}

func main() {
	for _, c := range chunk("one two three four five six seven", 4, 1) {
		fmt.Printf("%q\n", c)
	}
	var ix Index
	ix.Add("a slice has a pointer, length and capacity")
	ix.Add("a channel carries values between goroutines")
	ix.Add("a map write to nil panics")
	for _, h := range ix.Search("slice capacity and length", 2) {
		fmt.Printf("%.2f %s\n", h.Score, h.Text)
	}
}
