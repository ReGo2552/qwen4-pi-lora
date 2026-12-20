package main

import (
	"flag"
	"fmt"
	"image/png"
	"os"
)

func main() {
	q := flag.Int("threshold", 1, "minimum visible alpha (0..255)")
	flag.Parse()
	if flag.NArg() != 1 || *q < 0 || *q > 255 {
		fmt.Fprintln(os.Stderr, "usage: spritebounds [-threshold 1] FILE")
		os.Exit(2)
	}
	f, e := os.Open(flag.Arg(0))
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	defer f.Close()
	img, e := png.Decode(f)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	p := AlphaBounds(img, uint8(*q))
	fmt.Printf("%d %d %d %d\n", p.Min.X, p.Min.Y, p.Max.X, p.Max.Y)
}
