package patternwheel

import (
	"slices"
	"testing"
)

func TestFreezesPalette(t *testing.T) {
	s := []string{"a", "b", "c"}
	w := New(s)
	s[0] = "z"
	if got := w.Take(4); !slices.Equal(got, []string{"a", "b", "c", "a"}) {
		t.Fatal(got)
	}
}
