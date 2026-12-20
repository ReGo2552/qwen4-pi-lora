package quiltbits

import (
	"sync"
	"testing"
)

func TestTwoPedals(t *testing.T) {
	var p Panel
	entered := make(chan int, 2)
	release := make(chan struct{})
	var wg sync.WaitGroup
	for _, slot := range []int{1, 4} {
		wg.Add(1)
		go func(i int) { defer wg.Done(); p.Touch(i, func() { entered <- i; <-release }) }(slot)
	}
	receiveWithin(t, entered)
	receiveWithin(t, entered)
	close(release)
	wg.Wait()
	if p.Mask() != 18 {
		t.Fatal(p.Mask())
	}
}
