package twowires

import (
	"context"
	"slices"
	"testing"
)

func TestLeftOnly(t *testing.T) {
	l := make(chan Event, 2)
	l <- Event{"north", 1}
	l <- Event{"north", 2}
	close(l)
	var got []int
	for e := range Merge(context.Background(), l, nil) {
		got = append(got, e.Serial)
	}
	if !slices.Equal(got, []int{1, 2}) {
		t.Fatal(got)
	}
}
