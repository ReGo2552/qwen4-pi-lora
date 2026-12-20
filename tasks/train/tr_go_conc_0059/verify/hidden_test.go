package renderparcel

import (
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
func TestMultipleParcels(t *testing.T) {
	gate := make(chan struct{})
	r := Raster{gate}
	s := []byte{1, 2, 3}
	a := r.Submit(s)
	s[2] = 9
	b := r.Submit(s)
	s[0] = 88
	empty := r.Submit(nil)
	close(gate)
	if hiddenReceive(t, a) != 6 || hiddenReceive(t, b) != 12 || hiddenReceive(t, empty) != 0 {
		t.Fatal("aliased parcel")
	}
	if _, ok := <-a; ok {
		t.Fatal("extra output")
	}
}
