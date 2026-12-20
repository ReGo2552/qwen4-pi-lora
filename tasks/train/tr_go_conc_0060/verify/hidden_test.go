package museumroute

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
func TestRouteAndPinnedReason(t *testing.T) {
	src := make(chan Stop, 1)
	src <- Stop{7, "upper"}
	close(src)
	dst := make(chan Stop, 1)
	if e := Transfer(context.Background(), src, dst); e != nil {
		t.Fatal(e)
	}
	if x := <-dst; x.Hall != 7 {
		t.Fatal(x)
	}
	dst <- Stop{}
	ctx, halt := context.WithCancelCause(context.Background())
	in := make(chan Stop)
	done := make(chan error, 1)
	go func() { done <- Transfer(ctx, in, nil) }()
	in <- Stop{3, "blue"}
	cause := errors.New("school group left")
	halt(cause)
	if e := hiddenReceive(t, done); e != cause {
		t.Fatal(e)
	}
}
