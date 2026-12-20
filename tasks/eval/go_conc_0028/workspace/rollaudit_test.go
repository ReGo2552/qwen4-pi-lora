package rollaudit

import (
	"slices"
	"testing"
)

func TestEvenRanges(t *testing.T) {
	got := Ranges(8, 4)
	want := []Span{{0, 2}, {2, 4}, {4, 6}, {6, 8}}
	if !slices.Equal(got, want) {
		t.Fatal(got)
	}
	if n := Count([]int{2, 4, 6, 9}, 2, func(x int) bool { return x%2 == 0 }); n != 3 {
		t.Fatal(n)
	}
}
