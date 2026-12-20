package frametwin

import (
	"context"
	"testing"
	"time"
)

func TestTail(t *testing.T) {
	s := make(chan int, 2)
	s <- 0
	s <- 9
	close(s)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	r := Preview(ctx, s)
	if v := receiveWithin(t, r); v != (Twin{0, 9, true}) {
		t.Fatalf("first caption lacks its lookahead: %+v", v)
	}
	if v := receiveWithin(t, r); v != (Twin{Here: 9}) {
		t.Fatalf("wrong tail: %+v", v)
	}
	select {
	case _, ok := <-r:
		if ok {
			t.Fatal("extra output")
		}
	case <-time.After(time.Second):
		t.Fatal("not closed")
	}
}
