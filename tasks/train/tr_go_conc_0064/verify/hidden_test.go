package turnletter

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

func TestIndependentColumnsAndOrder(t *testing.T) {
	repeat := []Command{{0, func(p int) int { return p * 2 }}, {0, func(p int) int { return p - 1 }}}
	if x := Apply([]int{5}, repeat); !slices.Equal(x, []int{9}) {
		t.Fatalf("sequential transforms of one column: %v", x)
	}
	started := make(chan int, 2)
	resume := make(chan struct{})
	fn := func(x int) int { started <- x; <-resume; return x * 2 }
	plus := func(x int) int { return x + 1 }
	seed := []int{3, 4}
	res := make(chan []int, 1)
	go func() { res <- Apply(seed, []Command{{-1, nil}, {1, fn}, {0, fn}, {1, plus}, {0, plus}, {2, nil}}) }()
	hiddenReceive(t, started)
	hiddenReceive(t, started)
	close(resume)
	if got := hiddenReceive(t, res); !slices.Equal(got, []int{7, 9}) || !slices.Equal(seed, []int{3, 4}) {
		t.Fatal(got, seed)
	}
}
