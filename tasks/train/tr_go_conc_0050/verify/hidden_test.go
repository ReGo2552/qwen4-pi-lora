package dualplate

import (
	"context"
	"testing"
	"time"
)

func hiddenReceive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("channel closed before a value arrived")
		}
		return v
	case <-timer.C:
		t.Fatal("no reply before watchdog")
	}
	var zero T
	return zero
}
func hiddenEnded(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-ch:
	case <-timer.C:
		t.Fatal("operation stalled")
	}
}
func TestCompleteOrStop(t *testing.T) {
	in := make(chan Negative, 2)
	in <- Negative{5, 17}
	in <- Negative{8, 29}
	close(in)
	tags := make(chan int, 2)
	ink := make(chan byte, 2)
	if e := Split(context.Background(), in, tags, ink); e != nil {
		t.Fatal(e)
	}
	if <-tags != 5 || <-ink != 17 || <-tags != 8 || <-ink != 29 {
		t.Fatal("bad order")
	}
	tags <- 99
	ink <- 7
	src := make(chan Negative, 1)
	src <- Negative{9, 9}
	ctx, c := context.WithCancel(context.Background())
	tag := make(chan int)
	e := make(chan error, 1)
	go func() { e <- Split(ctx, src, tag, nil) }()
	hiddenReceive(t, tag)
	c()
	if hiddenReceive(t, e) != context.Canceled {
		t.Fatal("missing cancellation")
	}
}
