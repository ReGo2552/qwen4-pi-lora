package booth

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

func TestRepeatedLeaveDoesNotReleaseNextOwner(t *testing.T) {
	f := NewFloor(1)
	a, _ := f.Enter(context.Background())
	a.Leave()
	b, _ := f.Enter(context.Background())
	defer b.Leave()
	var w sync.WaitGroup
	for range 12 {
		w.Add(1)
		go func() { defer w.Done(); a.Leave() }()
	}
	w.Wait()
	if got := f.Busy(); got != 1 {
		t.Fatalf("old pass released current occupant: %d", got)
	}
}
func TestCancelledVisitor(t *testing.T) {
	f := NewFloor(0)
	ctx, c := context.WithCancel(context.Background())
	c()
	if p, e := f.Enter(ctx); p != nil || !errors.Is(e, context.Canceled) {
		t.Fatal(p, e)
	}
	a, _ := f.Enter(context.Background())
	defer a.Leave()
	ctx, c = context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer c()
	if p, e := f.Enter(ctx); p != nil || !errors.Is(e, context.DeadlineExceeded) {
		t.Fatal(p, e)
	}
}
