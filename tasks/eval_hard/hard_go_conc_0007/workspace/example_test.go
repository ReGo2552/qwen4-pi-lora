package cuejoin_test

import (
	"context"
	. "example.org/cuejoin"
	"fmt"
)

func ExampleMerge() {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	in := make(chan Cue, 2)
	in <- Cue{Tick: 1, Text: "intro"}
	in <- Cue{Tick: 3, Watermark: true}
	cue := <-Merge(ctx, in)
	fmt.Println(cue.Tick, cue.Text)
	// Output:
	// 1 intro
}
