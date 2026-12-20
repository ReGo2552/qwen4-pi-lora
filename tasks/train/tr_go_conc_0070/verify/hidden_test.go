package bucketshutter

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

func TestManualSteps(t *testing.T) {
	first := make(chan int, 2)
	first <- 8
	first <- -8
	close(first)
	snap := make(chan int, 1)
	if e := Collect(context.Background(), first, nil, snap); e != nil || len(snap) != 1 || <-snap != 0 {
		t.Fatalf("zero-valued series not recorded: %v", e)
	}
	c, stop := context.WithCancel(context.Background())
	defer stop()
	in := make(chan int)
	trigger := make(chan struct{})
	out := make(chan int)
	done := make(chan error, 1)
	go func() { done <- Collect(c, in, trigger, out) }()
	trigger <- struct{}{}
	if hiddenReceive(t, out) != 0 {
		t.Fatal("empty shutter")
	}
	in <- 4
	in <- -2
	trigger <- struct{}{}
	if hiddenReceive(t, out) != 2 {
		t.Fatal("batch total")
	}
	close(trigger)
	in <- 0
	close(in)
	if hiddenReceive(t, out) != 0 || hiddenReceive(t, done) != nil {
		t.Fatal("zero-valued tail")
	}
}
