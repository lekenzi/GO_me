// Command tokencount reads standard input and prints a token estimate.
package main

import (
	_ "embed"
	"flag"
	"fmt"
	"io"
	"log"
	"os"

	"github.com/lekenzi/tokencount"
)

var version = "dev" // replaced at build time with -ldflags

//go:embed usage.txt
var usage string // the file's content, compiled into the binary

func main() {
	showVersion := flag.Bool("version", false, "print the version")
	flag.Usage = func() { fmt.Fprint(os.Stderr, usage) }
	flag.Parse()
	if *showVersion {
		fmt.Println(version)
		return
	}
	text, err := io.ReadAll(os.Stdin)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(tokencount.Estimate(string(text)))
}
