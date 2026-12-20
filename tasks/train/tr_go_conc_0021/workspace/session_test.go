package warpboard

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestOperationWhileDeviceIsBusy(t *testing.T) {
	n := 2
	d := New(n)
	opened := make(chan struct{})
	release := make(chan struct{})
	finished := make(chan struct{})
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	var once sync.Once
	resume := func() { once.Do(func() { close(release) }) }
	defer resume()
	go func() {
		defer close(finished)
		d.TestWarp(func(sample int) int {
			close(opened)
			<-release
			return sample*3 + 9
		})
	}()
	select {
	case <-opened:
	case <-timer.C:
		t.Fatal("device callback never entered")
	}
	changed := make(chan struct{})
	go func() { d.SetCeiling(n + 3); close(changed) }()
	select {
	case <-changed:
	case <-timer.C:
		t.Fatal("independent control is blocked by callback")
	}
	resume()
	select {
	case <-finished:
	case <-timer.C:
		t.Fatal("device did not return after release")
	}
	want := [3]int{n + 3, n + 3, 1}
	if got := d.Inspect(); got != want {
		t.Fatalf("after the simultaneous action: got %v, want %v", got, want)
	}
}
func TestIndependentSessions(t *testing.T) {
	left := New(2)
	right := New(2)
	before := right.Inspect()
	left.SetCeiling(7)
	if got := right.Inspect(); got != before {
		t.Fatalf("state shared across sessions: %v / %v", got, before)
	}
}
func TestParallelObservation(t *testing.T) {
	d := New(2)
	start := make(chan struct{})
	joined := make(chan struct{})
	var wg sync.WaitGroup
	for i := 0; i < 6; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 1; j < 12; j++ {
				_ = d.Inspect()
			}
		}()
	}
	go func() { wg.Wait(); close(joined) }()
	close(start)
	for i := 0; i < 3; i++ {
		d.SetCeiling(i + 1)
	}
	select {
	case <-joined:
	case <-time.After(2 * time.Second):
		t.Fatal("readers did not finish")
	}
}

func TestUncontendedDevice(t *testing.T) {
	for _, n := range []int{1, 4, 13} {
		t.Run(fmt.Sprintf("start_%d", n), func(t *testing.T) {
			d := New(n)
			hits := 0
			var offered int
			d.TestWarp(func(sample int) int {
				hits++
				offered = sample
				return sample*3 + 9
			})
			if hits != 1 {
				t.Fatalf("device calls: %d", hits)
			}
			if offered != n {
				t.Fatalf("wrong measurement input: %d", offered)
			}
			want := [3]int{min(3*n+9, 2*n+8), 2*n + 8, 1}
			if got := d.Inspect(); got != want {
				t.Fatalf("after normal receipt: got %v want %v", got, want)
			}
		})
	}
}
