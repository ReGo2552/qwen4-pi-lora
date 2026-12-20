package claytrials

import (
	"slices"
	"testing"
)

func TestIndependentClay(t *testing.T) {
	shape := []int{1, 2}
	got := Score(shape, []Trial{func(s []int) int { s[0] = 9; return s[0] + s[1] }, func(s []int) int { return s[0] }})
	if !slices.Equal(got, []int{11, 1}) || shape[0] != 1 {
		t.Fatalf("trial shared a mutable shape: scores=%v input=%v", got, shape)
	}
}
