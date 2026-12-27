package main

import "fmt"

type Usage struct {
	In, Out int
}

func (u Usage) Total() int { return u.In + u.Out } // reads a copy

func (u *Usage) Add(in, out int) { // changes the original
	u.In += in
	u.Out += out
}

type Celsius float64 // any named type can have methods, not only structs

func (c Celsius) String() string { return fmt.Sprintf("%.1f°C", float64(c)) }

func NewUsage(in int) *Usage { // a "constructor" is only a function
	return &Usage{In: in}
}

func main() {
	u := Usage{In: 10}
	u.Add(5, 20) // Go takes &u for you
	fmt.Println(u.Total())
	fmt.Printf("%+v\n", u)
	fmt.Println(u == Usage{In: 15, Out: 20}) // structs compare by value
	fmt.Println(Celsius(21.55))              // Println finds String() by itself
	fmt.Println(NewUsage(3).Total())
}
