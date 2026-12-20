package frametwin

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

func TestLookaheadAndCancel(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	src := make(chan int, 3)
	src <- 7
	src <- -2
	src <- 0
	close(src)
	out := Preview(ctx, src)
	for _, w := range []Twin{{7, -2, true}, {-2, 0, true}, {Here: 0}} {
		if v := hiddenReceive(t, out); v != w {
			t.Fatalf("window %+v; want %+v", v, w)
		}
	}
	select {
	case _, ok := <-out:
		if ok {
			t.Fatal("extra window")
		}
	case <-time.After(time.Second):
		t.Fatal("stream still open")
	}
	live, leave := context.WithCancel(context.Background())
	defer leave()
	in := make(chan int)
	r := Preview(live, in)
	for _, v := range []int{2, 4} {
		select {
		case in <- v:
		case <-time.After(time.Second):
			t.Fatal("failed to read ahead")
		}
	}
	leave()
	timer := time.After(time.Second)
	for {
		select {
		case _, ok := <-r:
			if !ok {
				return
			}
		case <-timer:
			t.Fatal("sender retained")
		}
	}
}
