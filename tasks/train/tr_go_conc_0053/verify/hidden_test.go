package colortoll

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
func TestLaterGaugeBeforeCancel(t *testing.T) {
	quiet := make(chan int)
	later := make(chan int)
	ctx, c := context.WithCancel(context.Background())
	res := make(chan Sample, 1)
	go func() {
		r, e := Census(ctx, [3]<-chan int{quiet, nil, later})
		if e != context.Canceled {
			r.Count = -1
		}
		res <- r
	}()
	select {
	case later <- 12:
	case <-time.After(time.Second):
		t.Fatal("quiet gauge blocked selection")
	}
	c()
	if v := hiddenReceive(t, res); v != (Sample{12, 1}) {
		t.Fatal(v)
	}
	d := make(chan int, 2)
	d <- 4
	d <- 7
	close(d)
	r, e := Census(context.Background(), [3]<-chan int{d, nil, nil})
	if e != nil || r != (Sample{4, 1}) {
		t.Fatal(r, e)
	}
}
