package sampleballot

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

func TestReceiptCancellation(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	board := make(chan Card)
	type result struct {
		n int
		e error
	}
	done := make(chan result, 1)
	go func() { n, e := Poll(ctx, []int{9, 7, 5, 4}, board); done <- result{n, e} }()
	next := func() Card {
		t.Helper()
		select {
		case x := <-board:
			return x
		case v := <-done:
			t.Fatalf("board ended during polling: %+v", v)
		case <-time.After(time.Second):
			t.Fatal("next card not presented")
		}
		return Card{}
	}
	a := next()
	if a.Image != 9 {
		t.Fatal(a.Image)
	}
	a.Reply <- true
	b := next()
	close(b.Reply)
	c := next()
	if b.Image != 7 || c.Image != 5 {
		t.Fatal("bad presentation order")
	}
	stop()
	x := hiddenReceive(t, done)
	if x.n != 1 || x.e != context.Canceled {
		t.Fatal(x)
	}
	select {
	case c.Reply <- true:
	default:
		t.Fatal("late single reply blocked user")
	}
}
