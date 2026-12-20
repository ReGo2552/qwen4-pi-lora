package rollcall

import (
	"context"
	"testing"
	"time"
)

func TestRepeatedDuets(t *testing.T) {
	b := New(2)
	for round := 0; round < 4; round++ {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		result := make(chan error, 2)
		for _, part := range []string{"low", "high"} {
			go func(name string) { result <- b.Arrive(ctx, name) }(part)
		}
		first, second := <-result, <-result
		cancel()
		if first != nil || second != nil {
			t.Fatalf("rehearsal %d: %v / %v", round, first, second)
		}
		if b.Round() != uint64(round+1) || b.Waiting() != 0 {
			t.Fatal(b.Round(), b.Waiting())
		}
	}
}
func TestSmallPracticeRoom(t *testing.T) {
	for _, size := range []int{-3, 0, 1} {
		b := New(size)
		if e := b.Arrive(context.Background(), "solo"); e != nil || b.Round() != 1 {
			t.Fatal(size, e, b.Round())
		}
	}
}
