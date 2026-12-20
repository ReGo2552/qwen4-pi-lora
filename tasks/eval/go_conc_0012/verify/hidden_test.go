package reviewlog

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
)

func TestFinalReviewsDrained(t *testing.T) {
	r := New(8)
	for _, e := range []string{"pen", "brush", "paper", "ink", "linen", "wax"} {
		if !r.Append(e) {
			t.Fatal(e)
		}
	}
	got := r.Close()
	if !slices.Equal(got, []string{"pen", "brush", "paper", "ink", "linen", "wax"}) {
		t.Fatalf("drained %v", got)
	}
	got[0] = "edit"
	if r.Close()[0] != "pen" {
		t.Fatal("shared result")
	}
}
func TestConcurrentClose(t *testing.T) {
	r := New(0)
	var wg sync.WaitGroup
	var accepted atomic.Int32
	start := make(chan struct{})
	for k := 0; k < 4; k++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for i := 0; i < 24; i++ {
				if r.Append("card") {
					accepted.Add(1)
				}
			}
		}()
	}
	close(start)
	r.Close()
	wg.Wait()
	if got := len(r.Close()); got != int(accepted.Load()) {
		t.Fatalf("accepted %d got %d", accepted.Load(), got)
	}
}
