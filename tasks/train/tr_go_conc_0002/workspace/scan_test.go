package direction

import (
	"context"
	"errors"
	"testing"
)

func TestDocumentedSession(t *testing.T) {
	input := []int{1, -1, 0, 0, -1, 1, -2}
	for _, n := range []int{1, 2, 3, len(input) + 1} {
		s, e := Scan(context.Background(), input, n, nil)
		if e != nil || s.Value() != 3 {
			t.Fatalf("workers=%d: value=%d error=%v; want %d", n, s.Value(), e, 3)
		}
	}
}
func TestAlreadyCancelled(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	stop()
	visited := false
	_, err := Scan(ctx, []int{1}, 3, func(int) { visited = true })
	if !errors.Is(err, context.Canceled) || visited {
		t.Fatalf("err=%v scheduled=%v", err, visited)
	}
}
func TestPartitionContract(t *testing.T) {
	for n := 0; n < 11; n++ {
		for _, w := range []int{-1, 0, 1, 2, 5, 21} {
			s := partition(n, w)
			next := 0
			for _, part := range s {
				if part.begin != next || part.end <= part.begin || part.end > n {
					t.Fatalf("n=%d w=%d span=%+v", n, w, part)
				}
				next = part.end
			}
			if next != n {
				t.Fatalf("unvisited suffix: n=%d w=%d next=%d", n, w, next)
			}
		}
	}
}
