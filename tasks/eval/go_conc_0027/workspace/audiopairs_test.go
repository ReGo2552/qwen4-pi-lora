package audiopairs

import (
	"context"
	"slices"
	"testing"
)

func TestStereo(t *testing.T) {
	l, r := make(chan int, 3), make(chan int, 3)
	for _, v := range []int{1, 2, 3} {
		l <- v
		r <- 10 * v
	}
	close(l)
	close(r)
	var got []Pair
	for p := range Zip(context.Background(), l, r) {
		got = append(got, p)
	}
	if !slices.Equal(got, []Pair{{1, 10}, {2, 20}, {3, 30}}) {
		t.Fatal(got)
	}
}
