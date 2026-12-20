package crossslips

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestPendingWordNeedsBothErasures(t *testing.T) {
	b := New(4, 5)
	a := put(t, b, Word{0, 1, 'V', "XX"})
	z := put(t, b, Word{0, 3, 'V', "YY"})
	w := Word{1, 1, 'H', "BEE"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	type result struct {
		h Ticket
		e error
	}
	done := make(chan result, 1)
	go func() { h, e := b.Place(ctx, w); done <- result{h, e} }()
	for b.Waiting() == 0 {
		select {
		case r := <-done:
			t.Fatalf("conflicting crossword slipped through: %v", r.e)
		case <-ctx.Done():
			t.Fatal("word never queued")
		default:
			time.Sleep(time.Millisecond)
		}
	}
	b.Lift(a)
	if ok, e := b.Can(w); ok || e != nil {
		t.Fatalf("one remaining mismatch: %v %v", ok, e)
	}
	if _, ok := b.Snapshot().Letters[Cell{1, 2}]; ok {
		t.Fatal("middle letter leaked from blocked word")
	}
	b.Lift(z)
	select {
	case r := <-done:
		if r.e != nil || !b.Lift(r.h) {
			t.Fatalf("word was not admitted: %v", r.e)
		}
	case <-ctx.Done():
		t.Fatal("last lift did not unblock")
	}
}
func TestForeignProofAndCancelledWaiter(t *testing.T) {
	a, b := New(6, 7), New(6, 7)
	foreign := put(t, a, across)
	local := put(t, b, across)
	if b.Lift(foreign) {
		t.Fatal("foreign ticket number collided")
	}
	ctx, stop := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer stop()
	if _, e := b.Place(ctx, across); !errors.Is(e, context.DeadlineExceeded) {
		t.Fatalf("parallel same-direction placement %v", e)
	}
	if b.Waiting() != 0 || b.Snapshot().Words != 1 || !b.Lift(local) {
		t.Fatal("cancellation damaged original word")
	}
}
