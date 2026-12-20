package sequencegate

import (
	"slices"
	"strconv"
	"testing"
)

func TestReplayDoesNotReplaceOriginal(t *testing.T) {
	g := New(6)
	g.Submit(Receipt{8, "original"})
	g.Submit(Receipt{11, "future"})
	g.Submit(Receipt{8, "replay"})
	g.Submit(Receipt{7, "middle"})
	got := g.Submit(Receipt{6, "begin"})
	want := []Receipt{{6, "begin"}, {7, "middle"}, {8, "original"}}
	if !slices.Equal(got, want) || g.Next() != 9 {
		t.Fatalf("duplicate rewrote pending receipt: %v", got)
	}
	if len(g.Submit(Receipt{8, "late"})) != 0 {
		t.Fatal("resent")
	}
}
func TestConcurrentPrefixNoLoss(t *testing.T) {
	g := New(0)
	ch := make(chan []Receipt, 32)
	for i := 0; i < 32; i++ {
		go func(n int) { ch <- g.Submit(Receipt{n, strconv.Itoa(n)}) }(i)
	}
	seen := map[int]bool{}
	for range 32 {
		batch := <-ch
		for j, r := range batch {
			if seen[r.Seq] || (j > 0 && batch[j-1].Seq+1 != r.Seq) {
				t.Fatal(batch)
			}
			seen[r.Seq] = true
		}
	}
	if len(seen) != 32 || g.Next() != 32 {
		t.Fatal(len(seen), g.Next())
	}
}
