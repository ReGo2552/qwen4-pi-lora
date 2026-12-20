package oilstencil

import (
	"io"
	"strings"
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
func TestOverlappingCarriage(t *testing.T) {
	p := New(strings.NewReader("0123456789"))
	barrier := make(chan struct{})
	bad := make(chan bool, 8)
	for k := 0; k < 8; k++ {
		go func(i int) {
			<-barrier
			ok := true
			for j := 0; j < 70; j++ {
				v, e := p.ReadAt(int64(i))
				ok = ok && e == nil && v == byte(48+i)
			}
			bad <- !ok
		}(k)
	}
	close(barrier)
	for i := 0; i < 8; i++ {
		if hiddenReceive(t, bad) {
			t.Fatal("another reader moved the port")
		}
	}
	if _, e := p.ReadAt(100); e != io.EOF {
		t.Fatal(e)
	}
}
