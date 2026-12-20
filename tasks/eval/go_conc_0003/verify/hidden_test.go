package captionpool

import (
	"context"
	"errors"
	"runtime"
	"sync/atomic"
	"testing"
	"time"
)

func TestOutOfOrderCallbacks(t *testing.T) {
	denied := errors.New("missing caption")
	ctx, stop := context.WithTimeout(context.Background(), 3*time.Second)
	defer stop()
	readyA, leavingB := make(chan struct{}), make(chan struct{})
	var attempts atomic.Int32
	out := Process([]string{"a", "b"}, 2, func(s string) (string, error) {
		attempts.Add(1)
		switch s {
		case "a":
			close(readyA)
			select {
			case <-leavingB:
			case <-ctx.Done():
				return "", ctx.Err()
			}
			time.Sleep(40 * time.Millisecond)
			return "A", nil
		case "b":
			select {
			case <-readyA:
			case <-ctx.Done():
				return "", ctx.Err()
			}
			defer close(leavingB)
			return "B", denied
		default:
			return "", errors.New("unknown line")
		}
	})
	if len(out) != 2 || out[0].Text != "A" || out[0].Err != nil || out[1].Text != "B" || !errors.Is(out[1].Err, denied) || attempts.Load() != 2 {
		t.Fatalf("results do not match input %v", out)
	}
}
func TestBoundAndSlots(t *testing.T) {
	lines := []string{"morning", "bus", "late", "bus", "end", "map"}
	var active, over atomic.Int32
	result := Process(lines, 2, func(s string) (string, error) {
		if active.Add(1) > 2 {
			over.Add(1)
		}
		defer active.Add(-1)
		runtime.Gosched()
		return s + s, nil
	})
	if over.Load() != 0 || len(result) != len(lines) {
		t.Fatal(over.Load(), len(result))
	}
	for i, s := range lines {
		if result[i].Text != s+s {
			t.Errorf("slot %d: %+v", i, result[i])
		}
	}
}
func TestNoLines(t *testing.T) {
	r := Process(nil, 4, func(string) (string, error) { panic("unexpected job") })
	if len(r) != 0 {
		t.Fatal(r)
	}
}
