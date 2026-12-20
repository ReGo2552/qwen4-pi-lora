package firedglass

import (
	"sync"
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
func TestPulsesFromTwoKilns(t *testing.T) {
	r := New(19)
	r.Record(-5)
	s := make(chan struct{})
	var group sync.WaitGroup
	for _, n := range []int{8, 8, 8, 0} {
		group.Add(1)
		go func(v int) { defer group.Done(); <-s; r.Record(v) }(n)
	}
	close(s)
	group.Wait()
	if r.Left() != 0 {
		t.Fatal(r.Left())
	}
	hiddenEnded(t, r.Done())
	r.Record(99)
	hiddenEnded(t, New(-2).Done())
}
