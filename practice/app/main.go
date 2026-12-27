package main

import (
	"fmt"

	"github.com/lekenzi/tokencount"
)

func main() { fmt.Println(tokencount.Estimate("two modules, one workspace")) }
