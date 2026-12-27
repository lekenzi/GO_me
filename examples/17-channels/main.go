package main

import "fmt"

// chan<- int: this function may only send. <-chan int: only receive.
func produce(n int, out chan<- int) {
	for i := range n {
		out <- i // blocks until someone receives
	}
	close(out) // "no more values": only the sender closes
}

func square(in <-chan int, out chan<- int) {
	for v := range in { // ends when in is closed and drained
		out <- v * v
	}
	close(out)
}

func main() {
	nums, squares := make(chan int), make(chan int)
	go produce(5, nums)
	go square(nums, squares)
	for v := range squares {
		fmt.Print(v, " ")
	}
	fmt.Println()

	buf := make(chan string, 2) // buffered: sends block only when full
	buf <- "x"
	buf <- "y"
	close(buf)
	fmt.Println(<-buf, <-buf)
	v, ok := <-buf // closed and empty: zero value, ok is false
	fmt.Printf("%q %t\n", v, ok)
}
