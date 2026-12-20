package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: exhibitwalk DIRECTORY")
		os.Exit(2)
	}
	rows, e := DiscoverExhibits(os.DirFS(os.Args[1]), ".")
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	for _, p := range rows {
		fmt.Println(p)
	}
}
