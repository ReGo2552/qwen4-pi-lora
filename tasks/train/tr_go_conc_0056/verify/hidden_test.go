package clampboard

import (
	"context"
	"errors"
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
func TestNumberedJaws(t *testing.T) {
	a, b := make(Clamp, 1), make(Clamp, 1)
	a <- 13
	b <- 21
	mark := errors.New("end")
	if e := With(context.Background(), a, b, func(x, y int) error {
		if x != 13 || y != 21 {
			t.Fatal(x, y)
		}
		return mark
	}); e != mark {
		t.Fatal(e)
	}
	if <-a != 13 || <-b != 21 {
		t.Fatal("swapped clamps")
	}
	if e := With(context.Background(), a, a, nil); e != ErrIdentical {
		t.Fatal(e)
	}
}
func TestRollbackSeat(t *testing.T) {
	a, b := make(Clamp), make(Clamp, 1)
	ctx, stop := context.WithCancel(context.Background())
	ch := make(chan error, 1)
	go func() { ch <- With(ctx, a, b, nil) }()
	a <- 3
	stop()
	if hiddenReceive(t, a) != 3 || hiddenReceive(t, ch) != context.Canceled {
		t.Fatal("missing rollback")
	}
}
