package ringreferral

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestOtherEdition(t *testing.T) {
	m := New()
	m.Patch([]Mark{{2, 2}, {7, 8}}...)
	r, ok := m.Try(2)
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
func TestIncompleteContour(t *testing.T) {
	m := New()
	m.Patch([]Mark{{2, 5}, {5, 5}}...)
	if r, ok := m.Try(inquiry); ok {
		t.Fatalf("incomplete marks accepted: %+v", r)
	}
}
