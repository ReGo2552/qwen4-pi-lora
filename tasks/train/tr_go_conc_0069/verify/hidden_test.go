package wrapfixtures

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

func TestNestedTeardown(t *testing.T) {
	var s Stage
	seq := make(chan int, 4)
	s.Register(func() { seq <- 1 })
	s.Register(func() {
		if s.Register(func() { seq <- 9 }) {
			seq <- 8
		}
		s.Close()
		seq <- 2
	})
	done := make(chan struct{})
	go func() { s.Close(); close(done) }()
	hiddenEnded(t, done)
	if len(seq) != 2 || <-seq != 2 || <-seq != 1 || s.Register(func() {}) {
		t.Fatal("registration/order")
	}
}
