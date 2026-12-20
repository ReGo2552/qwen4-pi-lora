package wrapfixtures

import (
	"slices"
	"testing"
)

func TestWrapOrder(t *testing.T) {
	var s Stage
	var out []int
	for i := 1; i < 4; i++ {
		k := i
		s.Register(func() { out = append(out, k) })
	}
	s.Close()
	s.Close()
	if !slices.Equal(out, []int{3, 2, 1}) {
		t.Fatal(out)
	}
}
