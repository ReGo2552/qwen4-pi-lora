package foldregister

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOtherEdition(t *testing.T) {
	m := New()
	m.Patch([]Mark{{5, 1}, {7, 1}, {4, 2}, {8, 2}}...)
	r, ok := m.Try(6)
	if !ok || r.Value != 1 {
		t.Fatalf("other marks: %+v, %v; want %d", r, ok, 1)
	}
}
func TestAbandonIncomplete(t *testing.T) {
	m := New()
	m.Patch(opening...)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := m.Await(ctx, inquiry); done <- err }()
	timeout := time.After(time.Second)
	for m.Listeners() == 0 {
		select {
		case <-timeout:
			cancel()
			t.Fatal("reader never attached")
		case err := <-done:
			cancel()
			t.Fatalf("reader returned early: %v", err)
		default:
			time.Sleep(time.Millisecond)
		}
	}
	cancel()
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	case <-time.After(time.Second):
		t.Fatal("cancel did not detach")
	}
	if m.Listeners() != 0 {
		t.Fatal("listener survived cancellation")
	}
}
func TestFollowerNeverReturnsTheSuppliedRevision(t *testing.T) {
	m := New()
	m.Patch(opening...)
	rev := m.Patch(finishing)
	ctx, stop := context.WithTimeout(context.Background(), 25*time.Millisecond)
	defer stop()
	r, e := m.FollowNext(ctx, inquiry, rev)
	if !errors.Is(e, context.DeadlineExceeded) {
		t.Fatalf("same revision already stamped: %+v, %v", r, e)
	}
}
