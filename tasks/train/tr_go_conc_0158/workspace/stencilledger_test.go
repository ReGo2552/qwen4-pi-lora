package frostplate

import (
	"context"
	"testing"
)

func TestTwoSeamEndpointsAndCanceledSpectator(t *testing.T) {
	s := &StencilLedger{}
	if !s.Mark(2, true, 8) || s.Mark(2, true, 22) {
		t.Fatal("duplicate side accepted")
	}
	ctx, stop := context.WithCancel(context.Background())
	stop()
	if _, e := s.Wait(ctx, 2); e != context.Canceled {
		t.Fatal("one side should not publish", e)
	}
	ch := make(chan [2]int, 2)
	for i := 0; i < 2; i++ {
		go func() { p, _ := s.Wait(context.Background(), 2); ch <- p }()
	}
	s.Mark(2, false, 0)
	for i := 0; i < 2; i++ {
		if got := <-ch; got != [2]int{0, 8} {
			t.Fatalf("incorrect row endpoints: %v", got)
		}
	}
}
