package captionpipe

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestStopBlockedSend(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	src := make(chan string)
	dst := make(chan string)
	type answer struct {
		n int
		e error
	}
	done := make(chan answer, 1)
	go func() { n, e := Pump(ctx, src, dst); done <- answer{n, e} }()
	src <- "first"
	if <-dst != "first" {
		t.Fatal("first was dropped")
	}
	src <- "second"
	cancel()
	select {
	case a := <-done:
		if a.n != 1 || !errors.Is(a.e, context.Canceled) {
			t.Fatal(a)
		}
	case <-time.After(400 * time.Millisecond):
		go func() {
			select {
			case <-dst:
			case <-time.After(time.Second):
			}
		}()
		t.Fatal("backpressure ignores cancellation")
	}
	close(dst)
}
func TestEmptyIsNotWritten(t *testing.T) {
	s, ok := Normalize(" \n\t")
	if s != "" || ok {
		t.Fatal(s, ok)
	}
	a := make(chan string, 1)
	a <- " "
	close(a)
	dst := make(chan string)
	if n, e := Pump(context.Background(), a, dst); n != 0 || e != nil {
		t.Fatal(n, e)
	}
	close(dst)
}
