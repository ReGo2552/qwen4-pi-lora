package main

import (
	"fmt"
	"os"
)

func main() {
	s, e := WaveInfo(os.Stdin)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	fmt.Printf("%d channels, %d Hz, %d frames\n", s.Channels, s.SampleRate, s.Frames)
}
