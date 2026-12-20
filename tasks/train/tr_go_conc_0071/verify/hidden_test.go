package splicemark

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

func TestConcurrentConfirmations(t *testing.T) {
	r := New([]string{"A", "B", "C"})
	var wg sync.WaitGroup
	begin := make(chan struct{})
	for i := 0; i < 30; i++ {
		wg.Add(1)
		go func(v int) { defer wg.Done(); <-begin; r.Ack([]string{"A", "B", "C"}[v%3], v); _ = r.Frontier() }(i)
	}
	close(begin)
	wg.Wait()
	r.Ack("D", 100)
	r.Ack("A", -4)
	if r.Frontier() != 27 || New(nil).Frontier() != 0 {
		t.Fatal(r.Frontier())
	}
}
