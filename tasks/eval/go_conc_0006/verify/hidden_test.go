package twowires

import (
	"context"
	"slices"
	"testing"
	"time"
)

func TestFirstWireDoesNotEndSecond(t *testing.T) {
	a := make(chan Event)
	b := make(chan Event)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	out := Merge(ctx, a, b)
	a <- Event{"a", 1}
	<-out
	close(a)
	go func() {
		defer close(b)
		for _, n := range []int{9, 7, 5} {
			select {
			case b <- Event{"b", n}:
			case <-ctx.Done():
				return
			}
		}
	}()
	var got []int
	for e := range out {
		got = append(got, e.Serial)
	}
	if !slices.Equal(got, []int{9, 7, 5}) {
		t.Fatalf("second stream truncated %v", got)
	}
}
func TestBothNil(t *testing.T) {
	select {
	case _, ok := <-Merge(context.Background(), nil, nil):
		if ok {
			t.Fatal("unexpected event")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("nil inputs never ended")
	}
}
func TestCancelWhileOutputBlocked(t *testing.T) {
	a := make(chan Event)
	ctx, cancel := context.WithCancel(context.Background())
	out := Merge(ctx, a, nil)
	a <- Event{"a", 1}
	cancel()
	deadline := time.After(2 * time.Second)
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-deadline:
			t.Fatal("worker remained alive")
		}
	}
}
func TestRightAlone(t *testing.T) {
	b := make(chan Event, 2)
	b <- Event{"b", 18}
	b <- Event{"b", 32}
	close(b)
	var got []int
	for event := range Merge(context.Background(), nil, b) {
		got = append(got, event.Serial)
	}
	if !slices.Equal(got, []int{18, 32}) {
		t.Errorf("dropped surviving wire %v", got)
	}
}
