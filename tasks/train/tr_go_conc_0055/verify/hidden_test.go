package stampwinner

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
func TestWinnerAndObservers(t *testing.T) {
	s := New()
	start := make(chan struct{})
	wins := make(chan int, 12)
	for j := 0; j < 12; j++ {
		go func() {
			<-start
			if s.Publish(8) {
				wins <- 1
			} else {
				wins <- 0
			}
		}()
	}
	close(start)
	n := 0
	for i := 0; i < 12; i++ {
		n += hiddenReceive(t, wins)
	}
	if n != 1 {
		t.Fatal("winners", n)
	}
	for i := 0; i < 4; i++ {
		v, e := s.Wait(context.Background())
		if v != 8 || e != nil {
			t.Fatal(v, e)
		}
	}
}
