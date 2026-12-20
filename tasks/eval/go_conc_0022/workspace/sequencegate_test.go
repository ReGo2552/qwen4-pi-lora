package sequencegate

import (
	"slices"
	"testing"
)

func TestMissingNegativeOffset(t *testing.T) {
	g := New(-1)
	if x := g.Submit(Receipt{0, "end"}); len(x) != 0 {
		t.Fatal(x)
	}
	got := g.Submit(Receipt{-1, "first"})
	if !slices.Equal(got, []Receipt{{-1, "first"}, {0, "end"}}) || g.Next() != 1 {
		t.Fatal(got)
	}
}
