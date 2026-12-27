package main

import "fmt"

type Job struct {
	ID       string
	Attempts int
}

func bumpCopy(j Job)    { j.Attempts++ } // changes a copy
func bumpShared(j *Job) { j.Attempts++ } // changes the caller's value
func newJob(id string) *Job {
	j := Job{ID: id}
	return &j // safe: the compiler moves j to the heap
}

func main() {
	a := Job{ID: "a"}
	b := a // full copy, unlike Python
	b.Attempts = 9
	fmt.Println(a.Attempts, b.Attempts)

	bumpCopy(a)
	fmt.Println(a.Attempts)
	bumpShared(&a)
	fmt.Println(a.Attempts)

	p := newJob("heap")
	p.Attempts++ // auto-dereferenced: there is no -> in Go
	fmt.Println(*p)
}
