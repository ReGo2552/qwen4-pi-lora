package main

import (
	"fmt"
	"os"
)

func main() {
	if e := ListNotebooks(os.Stdin, os.Stdout); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
