package auditionpanic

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

func TestGroupProgressAfterOnePanic(t *testing.T) {
	if v := Measure([]Check{nil, func() int { return 0 }}); !slices.Equal(v, []Reading{{Failed: true}, {}}) {
		t.Fatalf("no cable looked like silence: %+v", v)
	}
	started := make(chan int, 2)
	ok := make(chan struct{})
	job := func(k int) Check {
		return func() int {
			started <- k
			<-ok
			if k == 2 {
				panic(17)
			}
			return k
		}
	}
	done := make(chan []Reading, 1)
	go func() { done <- Measure([]Check{job(2), nil, job(5)}) }()
	hiddenReceive(t, started)
	hiddenReceive(t, started)
	close(ok)
	v := hiddenReceive(t, done)
	if !slices.Equal(v, []Reading{{Failed: true}, {Failed: true}, {Level: 5}}) {
		t.Fatal(v)
	}
}
