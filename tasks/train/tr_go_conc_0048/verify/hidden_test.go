package quiltbits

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
func TestIndependentUpdates(t *testing.T) {
	var p Panel
	wait := make(chan struct{})
	in := make(chan int, 6)
	var g sync.WaitGroup
	for _, k := range []int{0, 3, 7, 18, 31, 3} {
		g.Add(1)
		go func(i int) { defer g.Done(); p.Touch(i, func() { in <- i; <-wait }) }(k)
	}
	for j := 0; j < 6; j++ {
		hiddenReceive(t, in)
	}
	close(wait)
	g.Wait()
	want := uint32(1) | 1<<3 | 1<<7 | 1<<18 | 1<<31
	if p.Mask() != want {
		t.Fatal(p.Mask())
	}
	p.Touch(-1, func() { t.Fatal("invalid pedal") })
	p.Touch(32, func() { t.Fatal("invalid pedal") })
}
