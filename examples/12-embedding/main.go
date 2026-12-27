package main

import "fmt"

type Logger struct{ prefix string }

func (l Logger) Log(msg string) { fmt.Println(l.prefix + msg) }
func (l Logger) Name() string   { return "logger" }
func (l Logger) Hello()         { l.Log("I am " + l.Name()) }

type Worker struct {
	Logger // embedded: a field with no name
	id     int
}

func (w Worker) Name() string { return "worker" } // shadows, does not override

func main() {
	w := Worker{Logger: Logger{prefix: "[w1] "}, id: 1}
	w.Log("started")      // promoted from Logger
	fmt.Println(w.Name()) // Worker's own
	w.Hello()             // Logger.Hello still calls Logger.Name
}
