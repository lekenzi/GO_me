package main

import "fmt"

// The consumer declares the interface it needs.
type Provider interface {
	Complete(prompt string) string
}

type Echo struct{}

func (Echo) Complete(p string) string { return "echo: " + p }

type Counting struct {
	calls int
	inner Provider
}

func (c *Counting) Complete(p string) string { // pointer receiver
	c.calls++
	return c.inner.Complete(p)
}

func ask(p Provider, q string) { fmt.Println(p.Complete(q)) }

func describe(v any) string {
	switch x := v.(type) { // type switch
	case nil:
		return "nil"
	case int:
		return fmt.Sprint("int ", x+1)
	case fmt.Stringer:
		return "has String()"
	default:
		return fmt.Sprintf("other: %T", x)
	}
}

func main() {
	c := &Counting{inner: Echo{}} // neither type mentions Provider
	ask(c, "hi")
	ask(c, "again")
	fmt.Println(c.calls)

	fmt.Println(describe(41), "|", describe("s"), "|", describe(nil))

	var p Provider = Echo{}
	_, ok := p.(*Counting) // type assertion, comma-ok form
	fmt.Println(ok)
}
