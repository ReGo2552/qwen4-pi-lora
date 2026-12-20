package bagstream

import (
	"context"
	"reflect"
	"testing"
	"time"
)

func TestTailAndOwnership(t *testing.T) {
	in := make(chan string, 5)
	for _, s := range []string{"a", "b", "c", "d", "e"} {
		in <- s
	}
	close(in)
	var parts [][]string
	for b := range Bags(context.Background(), in, 2) {
		parts = append(parts, b)
	}
	if !reflect.DeepEqual(parts, [][]string{{"a", "b"}, {"c", "d"}, {"e"}}) {
		t.Fatalf("missing or mutated batch: %v", parts)
	}
	parts[0][0] = "changed"
	if parts[1][0] != "c" {
		t.Fatal("aliased slices")
	}
}
func TestCancelStalledDelivery(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	in := make(chan string)
	out := Bags(ctx, in, 0)
	in <- "sample"
	cancel()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	for {
		select {
		case _, ok := <-out:
			if !ok {
				return
			}
		case <-timer.C:
			t.Fatal("worker never closed after cancellation")
		}
	}
}
