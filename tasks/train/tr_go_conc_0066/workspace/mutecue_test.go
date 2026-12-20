package mutecue

import (
	"context"
	"testing"
)

func TestResume(t *testing.T) {
	in := make(chan Cue, 5)
	for _, v := range []Cue{{Sample, 1}, {Mute, 0}, {Sample, 2}, {Live, 0}, {Sample, 0}} {
		in <- v
	}
	close(in)
	out := make(chan int, 4)
	if e := Booth(context.Background(), in, out); e != nil {
		t.Fatal(e)
	}
	if len(out) != 2 || <-out != 1 || <-out != 0 {
		t.Fatal("wrong audible sequence")
	}
}
