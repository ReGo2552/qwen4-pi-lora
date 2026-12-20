package trialpulse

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

func TestControlledAttempts(t *testing.T) {
	pulse := make(chan struct{})
	steps := make(chan int, 3)
	done := make(chan error, 1)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		done <- Try(ctx, pulse, 3, func(i int) error {
			steps <- i
			if i == 3 {
				return nil
			}
			return ErrNoAttempt
		})
	}()
	if n := hiddenReceive(t, steps); n != 1 {
		t.Fatal(n)
	}
	for i := 2; i <= 3; i++ {
		select {
		case pulse <- struct{}{}:
		case e := <-done:
			t.Fatalf("returned before timed attempt %d: %v", i, e)
		case <-time.After(time.Second):
			t.Fatal("missing pulse receive")
		}
		if n := hiddenReceive(t, steps); n != i {
			t.Fatal(n)
		}
	}
	if e := hiddenReceive(t, done); e != nil {
		t.Fatal(e)
	}
	active, leave := context.WithCancel(context.Background())
	defer leave()
	waiting := make(chan error, 1)
	entered := make(chan struct{})
	go func() { waiting <- Try(active, nil, 2, func(int) error { close(entered); return ErrNoAttempt }) }()
	hiddenEnded(t, entered)
	leave()
	if hiddenReceive(t, waiting) != context.Canceled {
		t.Fatal("late cancel")
	}
	if Try(context.Background(), nil, 0, nil) != ErrNoAttempt {
		t.Fatal("empty budget")
	}
}
