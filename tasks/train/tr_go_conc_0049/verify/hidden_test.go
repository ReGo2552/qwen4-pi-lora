package farewellreply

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
func TestClerkCanFinish(t *testing.T) {
	d := New()
	ctx, halt := context.WithCancel(context.Background())
	entered := make(chan struct{})
	out := make(chan struct{})
	finished := make(chan struct{})
	go func() { defer close(finished); d.Serve(ctx, func(int) int { close(entered); <-out; return 0 }) }()
	visitor, leave := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { _, e := d.Ask(visitor, 7); done <- e }()
	hiddenEnded(t, entered)
	leave()
	if hiddenReceive(t, done) != context.Canceled {
		t.Fatal("visitor stayed")
	}
	halt()
	close(out)
	hiddenEnded(t, finished)
}
