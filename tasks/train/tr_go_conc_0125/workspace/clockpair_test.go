package chimephase

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestClosedBellDoesNotAcknowledgeAChime(t *testing.T) {
	ticks, periods, out := make(chan int), make(chan int), make(chan int)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- RoundRobin(ctx, ticks, periods, out) }()
	periods <- 3
	ticks <- 7
	cancel()
	select {
	case e := <-done:
		if !errors.Is(e, context.Canceled) {
			t.Fatalf("undelivered bell accepted: %v", e)
		}
	case <-time.After(time.Second):
		t.Fatal("bell cancellation blocked")
	}
}
