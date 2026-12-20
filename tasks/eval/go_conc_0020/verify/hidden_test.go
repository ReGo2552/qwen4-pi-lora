package mosaicrun

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestSiblingDoesNotMaskFailure(t *testing.T) {
	base, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	failure := errors.New("glaze")
	ready := make(chan struct{})
	var finished atomic.Bool
	var starts, unexpected atomic.Int32
	err := Check(base, []int{1, 2, 3}, 2, func(ctx context.Context, n int) error {
		switch starts.Add(1) {
		case 1:
			select {
			case <-ready:
			case <-base.Done():
				return base.Err()
			}
			return failure
		case 2:
			close(ready)
			<-ctx.Done()
			finished.Store(true)
			return ctx.Err()
		default:
			unexpected.Add(1)
			return nil
		}
	})
	if !errors.Is(err, failure) || !finished.Load() || unexpected.Load() != 0 {
		t.Fatalf("returned %v, joined %t, extra %d", err, finished.Load(), unexpected.Load())
	}
}
func TestPreCanceledSkipsAll(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := Check(ctx, []int{1}, 0, func(_ context.Context, _ int) error { t.Fatal("callback after cancellation"); return nil }); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
}
func TestConcurrencyBound(t *testing.T) {
	var n, peak atomic.Int32
	err := Check(context.Background(), []int{0, 1, 2, 3, 4, 5, 6}, 2, func(_ context.Context, _ int) error {
		x := n.Add(1)
		for p := peak.Load(); x > p && !peak.CompareAndSwap(p, x); p = peak.Load() {
		}
		runtime.Gosched()
		n.Add(-1)
		return nil
	})
	if err != nil || peak.Load() > 2 || peak.Load() < 1 {
		t.Fatal(err, peak.Load())
	}
}
