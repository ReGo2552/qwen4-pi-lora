package exposurepair

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestDarkroomOutputBackpressure(t *testing.T) {
	m := New()
	m.Patch(opening...)
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	sink := make(chan Reading)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if e := m.MatchDarkroom(ctx, inquiry, sink); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatalf("blocked handoff: %v", e)
	}
	out := make(chan Reading, 1)
	if e := m.MatchDarkroom(context.Background(), inquiry, out); e != nil {
		t.Fatal(e)
	}
	if r := <-out; r.Value != answer {
		t.Fatal(r)
	}
	out <- Reading{}
}
