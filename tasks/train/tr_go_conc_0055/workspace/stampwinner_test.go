package stampwinner

import (
	"context"
	"testing"
)

func TestRepeatedColor(t *testing.T) {
	s := New()
	if !s.Publish(0) || s.Publish(0) {
		t.Fatal("same shade cannot win twice")
	}
}

func TestCancelledObserverDoesNotVote(t *testing.T) {
	s := New()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := s.Wait(ctx); e != context.Canceled {
		t.Fatal(e)
	}
	if !s.Publish(0) {
		t.Fatal("observer claimed the stamp")
	}
	if v, e := s.Wait(context.Background()); v != 0 || e != nil {
		t.Fatal(v, e)
	}
}
