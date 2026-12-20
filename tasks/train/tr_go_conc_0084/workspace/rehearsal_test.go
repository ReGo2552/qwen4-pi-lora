package pianoarc

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestSingerDepartureHasExplicitResult(t *testing.T) {
	m := New()
	m.Patch(opening...)
	sig := make(chan Reading)
	ctx, cancel := context.WithCancel(context.Background())
	done := m.ListenPhrase(ctx, inquiry, sig)
	cancel()
	select {
	case e, ok := <-done:
		if !ok || !errors.Is(e, context.Canceled) {
			t.Fatalf("missing terminal result %v %v", e, ok)
		}
	case <-time.After(time.Second):
		t.Fatal("listener did not quit")
	}
	if _, ok := <-done; ok {
		t.Fatal("terminal result sent twice")
	}
}
