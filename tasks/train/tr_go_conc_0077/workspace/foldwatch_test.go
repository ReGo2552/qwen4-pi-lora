package foldregister

import (
	"context"
	"testing"
	"time"
)

func TestFoldFollowerSkipsStampedEdition(t *testing.T) {
	m := New()
	m.Patch(opening...)
	rev := m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	out := make(chan Reading, 1)
	go func() { r, _ := m.FollowNext(ctx, inquiry, rev); out <- r }()
	select {
	case r := <-out:
		t.Fatalf("returned an already stamped sheet: %+v", r)
	case <-time.After(12 * time.Millisecond):
	}
	next := m.Patch(finishing)
	if _, ok := m.Try(inquiry); !ok {
		t.Fatal("published shape still unavailable")
	}
	select {
	case r := <-out:
		if r.Revision != next || r.Value != answer {
			t.Fatal(r)
		}
	case <-ctx.Done():
		t.Fatal("no fold update")
	}
}
