package coldtongs

import (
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
func TestControlCannotSteal(t *testing.T) {
	var x Tongs
	begin := make(chan struct{})
	end := make(chan struct{})
	e := make(chan error, 1)
	mark := errors.New("surface")
	go func() { e <- x.Inspect(func() error { close(begin); <-end; return mark }) }()
	hiddenEnded(t, begin)
	if v := x.Inspect(func() error { return nil }); v != ErrBusy {
		close(end)
		t.Fatal(v)
	}
	close(end)
	if hiddenReceive(t, e) != mark || x.InUse() {
		t.Fatal("cleanup failed")
	}
	if v := x.Inspect(func() error { return nil }); v != nil {
		t.Fatal(v)
	}
}
