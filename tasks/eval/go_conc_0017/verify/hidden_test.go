package rollcall

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

func registered(t *testing.T, b *Barrier, n int) {
	t.Helper()
	until := time.Now().Add(2 * time.Second)
	for b.Waiting() != n {
		if time.Now().After(until) {
			t.Fatalf("wait count %d want %d", b.Waiting(), n)
		}
		runtime.Gosched()
	}
}
func TestWithdrawAndRejoin(t *testing.T) {
	b := New(2)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	exited := make(chan error, 1)
	go func() { exited <- b.Arrive(ctx, "alto") }()
	registered(t, b, 1)
	if e := b.Arrive(context.Background(), "alto"); !errors.Is(e, ErrDuplicate) {
		t.Fatal(e)
	}
	cancel()
	if e := <-exited; !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if n := b.Waiting(); n != 0 {
		t.Fatalf("withdrawn singer still occupies a place: %d", n)
	}
	guard, stop := context.WithTimeout(context.Background(), 2*time.Second)
	defer stop()
	go func() { exited <- b.Arrive(guard, "alto") }()
	registered(t, b, 1)
	if e := b.Arrive(guard, "bass"); e != nil {
		t.Fatal(e)
	}
	if e := <-exited; e != nil {
		t.Fatal(e)
	}
	if b.Round() != 1 {
		t.Fatal(b.Round())
	}
}
func TestCanceledBeforeRegistration(t *testing.T) {
	b := New(1)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := b.Arrive(ctx, "solo"); !errors.Is(e, context.Canceled) || b.Round() != 0 {
		t.Fatal(e, b.Round())
	}
}
