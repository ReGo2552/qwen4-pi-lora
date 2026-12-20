package rollaudit

import (
	"slices"
	"sync/atomic"
	"testing"
)

func TestUnevenAndOversubscribed(t *testing.T) {
	for _, c := range []struct {
		n, w int
		want []Span
	}{{8, 3, []Span{{0, 3}, {3, 6}, {6, 8}}}, {2, 5, []Span{{0, 1}, {1, 2}}}, {3, -1, []Span{{0, 3}}}, {0, 0, nil}, {-2, 3, nil}} {
		got := Ranges(c.n, c.w)
		if !slices.Equal(got, c.want) {
			t.Fatalf("partition %d/%d: %v", c.n, c.w, got)
		}
	}
}
func TestExactlyOneVisit(t *testing.T) {
	vals := make([]int, 17)
	var seen [17]atomic.Int32
	for i := range vals {
		vals[i] = i
	}
	n := Count(vals, 5, func(i int) bool { seen[i].Add(1); return i%4 == 0 })
	if n != 5 {
		t.Fatal(n)
	}
	for i := range seen {
		if seen[i].Load() != 1 {
			t.Fatalf("visit count for %d = %d", i, seen[i].Load())
		}
	}
}
