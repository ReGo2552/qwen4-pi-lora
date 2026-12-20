package ratelimiter

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestHiddenConcurrentAllowAndQuota(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	l := NewLimiter(ctx, 50, 200*time.Millisecond)
	defer l.Close()

	var allowed atomic.Int64
	var wg sync.WaitGroup
	for g := 0; g < 16; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 20; i++ {
				if l.Allow("shared") {
					allowed.Add(1)
				}
				_ = l.Allow(fmt.Sprintf("k-%d-%d", id, i%3))
			}
		}(g)
	}
	wg.Wait()

	if got := allowed.Load(); got != 50 {
		t.Fatalf("expected exactly 50 allowed calls for shared key, got %d", got)
	}
}

func TestHiddenCloseStopsGoroutines(t *testing.T) {
	runtime.GC()
	time.Sleep(20 * time.Millisecond)
	before := runtime.NumGoroutine()

	for i := 0; i < 30; i++ {
		ctx, cancel := context.WithCancel(context.Background())
		l := NewLimiter(ctx, 5, 5*time.Millisecond)
		_ = l.Allow("k")
		l.Close()
		l.Close() // must be idempotent
		cancel()
	}

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		runtime.GC()
		if runtime.NumGoroutine() <= before+3 {
			return
		}
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("goroutine leak detected: before=%d after=%d", before, runtime.NumGoroutine())
}
