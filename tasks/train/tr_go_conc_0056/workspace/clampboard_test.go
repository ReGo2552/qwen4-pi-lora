package clampboard

import (
	"context"
	"testing"
	"time"
)

func TestPartialBorrow(t *testing.T) {
	a := make(Clamp)
	b := make(Clamp, 1)
	ctx, stop := context.WithCancel(context.Background())
	err := make(chan error, 1)
	go func() {
		err <- With(ctx, a, b, func(int, int) error { t.Error("both clamps were not available"); return nil })
	}()
	select {
	case a <- 8:
	case <-time.After(time.Second):
		t.Fatal("first clamp not borrowed")
	}
	stop()
	if got := receiveWithin(t, a); got != 8 {
		t.Fatal(got)
	}
	if receiveWithin(t, err) != context.Canceled {
		t.Fatal("bad cancellation")
	}
}
