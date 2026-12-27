package main

import "fmt"

func handle(name string, h func()) (err error) { // named result
	defer func() {
		if r := recover(); r != nil { // only works inside a deferred function
			err = fmt.Errorf("%s crashed: %v", name, r)
		}
	}()
	h()
	return nil
}

func main() {
	fmt.Println(handle("good", func() {}))
	fmt.Println(handle("bad", func() {
		var xs []int
		_ = xs[5]
	}))
	fmt.Println("still running")
}
