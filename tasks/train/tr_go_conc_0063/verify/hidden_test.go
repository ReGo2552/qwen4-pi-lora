package claytrials

import (
	"slices"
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

func TestTrialOwnership(t *testing.T) {
	seed := []int{6}
	trial := []Trial{func(s []int) int { s[0] = 99; return 7 }, func(s []int) int { return s[0] }}
	if g := Score(seed, trial); !slices.Equal(g, []int{7, 6}) || seed[0] != 6 {
		t.Fatalf("isolation probe: %v input %v", g, seed)
	}
	in := []int{3, 5}
	entered := make(chan int, 3)
	release := make(chan struct{})
	var list []Trial
	for i := 1; i <= 3; i++ {
		v := i
		list = append(list, func(x []int) int { x[0] = v; entered <- v; <-release; return x[0]*10 + x[1] })
	}
	out := make(chan []int, 1)
	go func() { out <- Score(in, list) }()
	for i := 0; i < 3; i++ {
		hiddenReceive(t, entered)
	}
	close(release)
	got := hiddenReceive(t, out)
	if !slices.Equal(got, []int{15, 25, 35}) || in[0] != 3 {
		t.Fatal(got, in)
	}
	if len(Score(nil, nil)) != 0 {
		t.Fatal("empty session")
	}
}
