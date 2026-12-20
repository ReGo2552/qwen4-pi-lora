package booth

import (
	"context"
	"errors"
	"testing"
)

// tryOn scopes the pass to the callback, including on an unsuccessful fitting.
func tryOn(ctx context.Context, f *Floor, visit func() error) error {
	p, e := f.Enter(ctx)
	if e != nil {
		return e
	}
	defer p.Leave()
	return visit()
}
func TestVisitCleanup(t *testing.T) {
	f := NewFloor(2)
	measurement := errors.New("tape missing")
	err := tryOn(context.Background(), f, func() error {
		if f.Busy() != 1 {
			t.Fatal("first visitor not counted")
		}
		return tryOn(context.Background(), f, func() error {
			if f.Busy() != 2 {
				t.Fatal("expected two visitors")
			}
			return measurement
		})
	})
	if !errors.Is(err, measurement) || f.Busy() != 0 {
		t.Fatal(err, f.Busy())
	}
}
func TestSecondVisitorWithdraws(t *testing.T) {
	floor := NewFloor(0)
	first, e := floor.Enter(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	defer first.Leave()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	called := false
	err := tryOn(ctx, floor, func() error { called = true; return nil })
	if !errors.Is(err, context.Canceled) || called || floor.Busy() != 1 {
		t.Fatal(err, called, floor.Busy())
	}
	first.Leave()
	if floor.Busy() != 0 {
		t.Fatal("expected empty booth")
	}
}
