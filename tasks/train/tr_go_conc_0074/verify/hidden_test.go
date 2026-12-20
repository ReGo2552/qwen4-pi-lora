package proofdesk

import (
	"context"
	"errors"
	"testing"
	"time"
)

func hiddenReceive[T any](t *testing.T, ch <-chan T) T {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case v, ok := <-ch:
		if !ok {
			t.Fatal("channel closed before a value arrived")
		}
		return v
	case <-timer.C:
		t.Fatal("no reply before watchdog")
	}
	var zero T
	return zero
}
func hiddenEnded(t *testing.T, ch <-chan struct{}) {
	t.Helper()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	select {
	case <-ch:
	case <-timer.C:
		t.Fatal("operation stalled")
	}
}

type scope struct{}

func TestDeadlineAndIndependentStop(t *testing.T) {
	p, c := context.WithCancel(context.WithValue(context.Background(), scope{}, 5))
	c()
	started := make(chan struct{})
	r := Start(p, func(ctx context.Context) error {
		if ctx.Value(scope{}) != 5 || ctx.Err() != nil {
			return errors.New("parent cleared or still canceled")
		}
		close(started)
		<-ctx.Done()
		return errors.New("closed by proof")
	})
	select {
	case <-started:
	case <-r.done:
		t.Fatalf("background proof inherited shutdown: %v", r.Wait(context.Background()))
	case <-time.After(time.Second):
		t.Fatal("proof did not start")
	}
	other, x := context.WithCancel(context.Background())
	x()
	if e := r.Wait(other); e != context.Canceled {
		t.Fatal(e)
	}
	r.Stop()
	a := r.Wait(context.Background())
	b := r.Wait(context.Background())
	if a == nil || a.Error() != "closed by proof" || a != b {
		t.Fatal(a, b)
	}
}
