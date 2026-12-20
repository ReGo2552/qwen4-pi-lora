package bagstream

import (
	"context"
	"slices"
	"testing"
)

type packingSlip struct {
	number int
	labels []string
}

func runPackingList(ctx context.Context, labels []string, perBag int) []packingSlip {
	scan := make(chan string, len(labels))
	for _, label := range labels {
		scan <- label
	}
	close(scan)
	var slips []packingSlip
	for packed := range Bags(ctx, scan, perBag) {
		slips = append(slips, packingSlip{number: len(slips) + 1, labels: packed})
	}
	return slips
}
func TestPackingSlips(t *testing.T) {
	cases := []struct {
		size   int
		labels []string
		want   [][]string
	}{
		{2, []string{"kite", "owl", "owl", "fork"}, [][]string{{"kite", "owl"}, {"owl", "fork"}}},
		{0, []string{"cup", "saucer"}, [][]string{{"cup"}, {"saucer"}}},
		{-2, []string{"tag"}, [][]string{{"tag"}}},
		{4, nil, nil},
	}
	for _, c := range cases {
		slips := runPackingList(context.Background(), c.labels, c.size)
		if len(slips) != len(c.want) {
			t.Fatalf("bags of %d: %v", c.size, slips)
		}
		for i, s := range slips {
			if s.number != i+1 || !slices.Equal(s.labels, c.want[i]) {
				t.Errorf("slip %d: %+v", i, s)
			}
		}
	}
}
