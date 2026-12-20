package ticketmatrix

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestCanceledGuideReturnsTurnstile(t *testing.T) {
	m := New()
	m.Patch(opening...)
	g := NewGate()
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	if err := g.Guide(ctx, m, inquiry, func(Reading) { t.Fatal("unexpected route") }); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatal(err)
	}
	m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	next, stop := context.WithTimeout(context.Background(), time.Second)
	defer stop()
	called := false
	if e := g.Guide(next, m, inquiry, func(r Reading) { called = r.Value == answer }); e != nil || !called {
		t.Fatalf("lost turnstile: %v %v", e, called)
	}
}
