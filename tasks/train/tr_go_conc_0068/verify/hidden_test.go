package bikeshuffle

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

func TestOpposedSwaps(t *testing.T) {
	r := New([]string{"lilac", "amber"})
	start := make(chan struct{})
	done := make(chan int, 2)
	for j := 0; j < 2; j++ {
		go func(i int) {
			<-start
			for k := 0; k < 201; k++ {
				if !r.Exchange(i, 1-i) {
					done <- 0
					return
				}
			}
			done <- 1
		}(j)
	}
	close(start)
	if hiddenReceive(t, done)+hiddenReceive(t, done) != 2 || r.At(0) != "lilac" || !r.Exchange(1, 1) {
		t.Fatal("lost labels")
	}
}
