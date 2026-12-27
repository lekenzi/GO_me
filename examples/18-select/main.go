package main

import (
	"fmt"
	"time"
)

func slow(d time.Duration) <-chan string {
	out := make(chan string, 1) // room for one, so the sender never gets stuck
	go func() {
		time.Sleep(d)
		out <- "answer"
	}()
	return out
}

func ask(d time.Duration) string {
	select { // waits on several channels; first one ready wins
	case r := <-slow(d):
		return r
	case <-time.After(50 * time.Millisecond):
		return "timed out"
	}
}

func main() {
	fmt.Println(ask(5 * time.Millisecond))
	fmt.Println(ask(500 * time.Millisecond))

	queue := make(chan int, 1)
	for i := range 3 {
		select {
		case queue <- i:
			fmt.Println("queued", i)
		default: // makes the select non-blocking
			fmt.Println("full, dropped", i)
		}
	}
}
