package main

import (
	"fmt"
	"os"
)

func main() {
	if e := NormalizeBreaks(os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
