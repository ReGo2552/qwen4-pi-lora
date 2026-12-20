package wipepad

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
func TestHandoffAndError(t *testing.T) {
	p := New(7)
	start := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	sent := errors.New("paint")
	go func() {
		done <- p.With(context.Background(), func(b []byte) error {
			close(start)
			<-release
			for i := range b {
				b[i] = 9
			}
			return sent
		})
	}()
	hiddenEnded(t, start)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if e := p.With(ctx, func([]byte) error { t.Error("canceled user entered"); return nil }); !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	close(release)
	if e := hiddenReceive(t, done); e != sent {
		t.Fatal(e)
	}
	if e := p.With(context.Background(), func(b []byte) error {
		for _, v := range b {
			if v != 0 {
				t.Fatal("not cleared")
			}
		}
		return nil
	}); e != nil {
		t.Fatal(e)
	}
}
func TestPanicStillLends(t *testing.T) {
	p := New(2)
	func() {
		defer func() { _ = recover() }()
		_ = p.With(context.Background(), func(b []byte) error { b[1] = 7; panic("cancel mark") })
	}()
	done := make(chan error, 1)
	go func() {
		done <- p.With(context.Background(), func(b []byte) error {
			if b[1] != 0 {
				return errors.New("retained")
			}
			return nil
		})
	}()
	if e := hiddenReceive(t, done); e != nil {
		t.Fatal(e)
	}
}
