package quietsink

import (
	"sync/atomic"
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
func TestDrainBeforeTeardown(t *testing.T) {
	var h Hanger
	in := make(chan int, 2)
	in <- 3
	in <- 4
	close(in)
	start := make(chan int, 2)
	allow := make(chan struct{})
	closed := make(chan int, 1)
	var sum atomic.Int64
	done := make(chan struct{})
	go func() {
		defer close(done)
		h.Run(in, 2, func(v int) { start <- v; <-allow; sum.Add(int64(v)) }, func() { closed <- int(sum.Load()) })
	}()
	hiddenReceive(t, start)
	hiddenReceive(t, start)
	close(allow)
	if hiddenReceive(t, closed) != 7 {
		t.Fatal("torn down before both workers returned")
	}
	hiddenEnded(t, done)
}
