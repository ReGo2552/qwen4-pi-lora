package patternwheel

import (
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

func TestWholeLabelClaims(t *testing.T) {
	colors := []string{"a", "b", "c", "d", "e", "f", "g"}
	w := New(colors)
	w.Take(0)
	start := make(chan struct{})
	res := make(chan string, 7)
	for i := 0; i < 7; i++ {
		go func() { <-start; res <- strings.Join(w.Take(3), "") }()
	}
	close(start)
	m := map[string]int{}
	for i := 0; i < 7; i++ {
		m[hiddenReceive(t, res)]++
	}
	for i := 0; i < 7; i++ {
		s := colors[i] + colors[(i+1)%7] + colors[(i+2)%7]
		if m[s] != 1 {
			t.Fatal(m)
		}
	}
	colors[0] = "q"
	if x := w.Take(1); x[0] != "a" || len(New(nil).Take(3)) != 0 {
		t.Fatal(x)
	}
}
