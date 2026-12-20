package heatcredits

import (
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

func TestCompetingLamps(t *testing.T) {
	s := New(10)
	gate := make(chan struct{})
	wins := make(chan bool, 20)
	for k := 0; k < 20; k++ {
		go func() { <-gate; wins <- s.Start(2) }()
	}
	close(gate)
	n := 0
	for k := 0; k < 20; k++ {
		if hiddenReceive(t, wins) {
			n++
		}
	}
	if n != 5 || s.Stock() != 0 || s.Start(-1) {
		t.Fatal(n, s.Stock())
	}
	for i := 0; i < 14; i++ {
		s.Tick()
	}
	if s.Stock() != 10 {
		t.Fatal(s.Stock())
	}
}
