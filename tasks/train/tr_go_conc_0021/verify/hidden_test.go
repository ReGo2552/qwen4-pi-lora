package warpboard

import (
	"sync"
	"testing"
	"time"
)

func TestInterleavingsAndExternalRead(t *testing.T) {
	for _, n := range []int{1, 3, 7, 19} {
		d := New(n)
		goIn := make(chan struct{})
		released := make(chan struct{})
		done := make(chan struct{})
		var once sync.Once
		resume := func() { once.Do(func() { close(released) }) }
		defer resume()
		deadline := time.After(2 * time.Second)
		go func() {
			defer close(done)
			d.TestWarp(func(sample int) int { _ = d.Inspect(); close(goIn); <-released; return sample*3 + 9 })
		}()
		select {
		case <-goIn:
		case <-deadline:
			t.Fatal("callback cannot inspect its own session")
		}
		applied := make(chan struct{})
		go func() { defer close(applied); d.SetCeiling(n + 3) }()
		select {
		case <-applied:
		case <-deadline:
			t.Fatal("operator could not commit during callback")
		}
		resume()
		select {
		case <-done:
		case <-deadline:
			t.Fatal("handler did not complete")
		}
		expected := [3]int{n + 3, n + 3, 1}
		if got := d.Inspect(); got != expected {
			t.Fatalf("seed=%d: got %v want %v", n, got, expected)
		}
	}
}

func TestNormalReceiptControl(t *testing.T) {
	n := 6
	d := New(n)
	calls := 0
	d.TestWarp(func(sample int) int {
		calls++
		if sample != n {
			t.Fatalf("offered %d", sample)
		}
		return sample*3 + 9
	})
	want := [3]int{min(3*n+9, 2*n+8), 2*n + 8, 1}
	if got := d.Inspect(); got != want || calls != 1 {
		t.Fatalf("uncontended => %v (%d calls) want %v", got, calls, want)
	}
}
