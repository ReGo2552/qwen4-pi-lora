package bagstream

import (
	"context"
	"slices"
	"testing"
)

func TestWholeBags(t *testing.T) {
	in := make(chan string, 4)
	for _, v := range []string{"oak", "elm", "fir", "ash"} {
		in <- v
	}
	close(in)
	var packs [][]string
	for b := range Bags(context.Background(), in, 2) {
		packs = append(packs, b)
	}
	if len(packs) != 2 || !slices.Equal(packs[0], []string{"oak", "elm"}) || !slices.Equal(packs[1], []string{"fir", "ash"}) {
		t.Fatal(packs)
	}
}
