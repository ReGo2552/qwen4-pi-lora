package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func main() {
	d, e := ResolveDisplay(os.Args[1:], os.Stdin)
	if e == nil {
		e = json.NewEncoder(os.Stdout).Encode(d)
	}
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
