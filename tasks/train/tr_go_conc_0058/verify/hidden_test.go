package embosslane

import (
	"context"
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
func TestDifferentAndSameLanes(t *testing.T) {
	p := New(4)
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	start := make(chan int, 4)
	for i := 0; i < 4; i++ {
		go func(k int) { p.Use(k, func() { start <- k; <-ctx.Done() }) }(i)
	}
	for j := 0; j < 4; j++ {
		hiddenReceive(t, start)
	}
	stop()
	var protected int
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 50; j++ {
				p.Use(2, func() { protected++ })
			}
		}()
	}
	wg.Wait()
	if protected != 400 || p.Use(4, func() { t.Fatal("outside") }) {
		t.Fatal(protected)
	}
}
