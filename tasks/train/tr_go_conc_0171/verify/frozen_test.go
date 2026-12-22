package cupdither

import (
	"context"
	"slices"
	"testing"
)

func TestUnpublishedComponents(t *testing.T) {
	rows := []struct {
		name    string
		initial []uint16
		links   []Link
		want    []uint16
	}{
		{
			"one-link-0",
			[]uint16{0xb953, 0x657f},
			[]Link{{0, 1, 11, 4}},
			[]uint16{0xb952, 0x657e},
		},
		{
			"fork-1",
			[]uint16{0x255c, 0xde53, 0xf7de, 0x318f},
			[]Link{{0, 1, 15, 12}, {0, 2, 6, 12}, {0, 3, 8, 0}},
			[]uint16{0x2000, 0x1, 0x55a, 0x2000},
		},
		{
			"directed-cycle-2",
			[]uint16{0xfdcb, 0xb35e, 0xea6, 0xe191},
			[]Link{{0, 1, 5, 13}, {1, 2, 9, 1}, {2, 0, 5, 0}, {2, 3, 5, 2}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x9491, 0x7d43},
			[]Link{{1, 1, 7, 4}},
			[]uint16{0x9491, 0x1440},
		},
		{
			"chain-back-4",
			[]uint16{0x7f3b, 0xba09, 0xeee9, 0x26c9, 0x4593},
			[]Link{{3, 4, 11, 2}, {2, 3, 12, 12}, {1, 2, 2, 8}, {0, 1, 6, 13}},
			[]uint16{0x7f3a, 0xba08, 0xee88, 0x608, 0x4080},
		},
		{
			"split-family-5",
			[]uint16{0x809f, 0x42dc, 0x6b14, 0x57a, 0xa42d, 0x4948},
			[]Link{{0, 1, 0, 3}, {2, 3, 5, 10}, {3, 4, 12, 10}},
			[]uint16{0x3, 0x4080, 0x314, 0x468, 0x8000, 0x4948},
		},
		{
			"two-labels-6",
			[]uint16{0xf454, 0x77f9, 0xca3e},
			[]Link{{0, 1, 0, 12}, {0, 1, 15, 6}, {1, 2, 6, 8}},
			[]uint16{0x1454, 0x3628, 0x4a3e},
		},
		{
			"one-link-7",
			[]uint16{0x5b95, 0x6730},
			[]Link{{0, 1, 12, 12}},
			[]uint16{0x5a80, 0x6620},
		},
		{
			"fork-8",
			[]uint16{0xa29a, 0xb98b, 0xf942, 0x6440},
			[]Link{{0, 1, 11, 13}, {0, 2, 10, 8}, {0, 3, 12, 15}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xda62, 0x4a25, 0x3b3c, 0x83f3},
			[]Link{{0, 1, 2, 8}, {1, 2, 1, 0}, {2, 0, 6, 6}, {2, 3, 10, 5}},
			[]uint16{0xc800, 0x4a20, 0x133c, 0x3f2},
		},
		{
			"self-port-10",
			[]uint16{0x3f7a, 0x0},
			[]Link{{1, 1, 12, 12}},
			[]uint16{0x3f7a, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x4cf6, 0xa6b7, 0x351, 0x4577, 0x84a1},
			[]Link{{3, 4, 4, 11}, {2, 3, 2, 15}, {1, 2, 1, 11}, {0, 1, 6, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x21cd, 0xe2d3, 0x2e6d, 0xdc40, 0xdb92, 0x8eac},
			[]Link{{0, 1, 5, 15}, {2, 3, 1, 8}, {3, 4, 12, 1}},
			[]uint16{0x105, 0xe080, 0x2e6c, 0x5c40, 0xc880, 0x8eac},
		},
		{
			"two-labels-13",
			[]uint16{0xfb1a, 0xe4aa, 0x7097},
			[]Link{{0, 1, 6, 10}, {0, 1, 6, 10}, {1, 2, 15, 0}},
			[]uint16{0x131a, 0xe080, 0x7},
		},
		{
			"one-link-14",
			[]uint16{0x81ff, 0xde9b},
			[]Link{{0, 1, 8, 2}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-15",
			[]uint16{0x4b40, 0x34e7, 0xa2c0, 0x14f8},
			[]Link{{0, 1, 5, 0}, {0, 2, 7, 13}, {0, 3, 6, 13}},
			[]uint16{0x4a40, 0x47, 0xa080, 0x14e8},
		},
		{
			"directed-cycle-16",
			[]uint16{0xa7e2, 0x7eb8, 0x23ce, 0x4333},
			[]Link{{0, 1, 7, 4}, {1, 2, 1, 8}, {2, 0, 11, 12}, {2, 3, 15, 0}},
			[]uint16{0xa6e0, 0x7ea8, 0x23ce, 0x4333},
		},
		{
			"self-port-17",
			[]uint16{0x7276, 0x507b},
			[]Link{{1, 1, 9, 1}},
			[]uint16{0x7276, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x7f0e, 0xb8f1, 0xa2f4, 0xa9b8, 0xfa46},
			[]Link{{3, 4, 1, 5}, {2, 3, 5, 2}, {1, 2, 6, 0}, {0, 1, 12, 9}},
			[]uint16{0x7e08, 0xa880, 0x14, 0x2828, 0x7a40},
		},
		{
			"split-family-19",
			[]uint16{0xd7a4, 0xb3da, 0x68a7, 0xfc1, 0x418e, 0x7874},
			[]Link{{0, 1, 1, 0}, {2, 3, 6, 0}, {3, 4, 11, 0}},
			[]uint16{0xd7a4, 0xb3da, 0x68a6, 0xfc0, 0x418e, 0x7874},
		},
		{
			"two-labels-20",
			[]uint16{0xa0e6, 0x3e99, 0xae53},
			[]Link{{0, 1, 0, 0}, {0, 1, 5, 12}, {1, 2, 0, 9}},
			[]uint16{0xa0e6, 0x1611, 0xae52},
		},
		{
			"one-link-21",
			[]uint16{0x87e9, 0x0},
			[]Link{{0, 1, 6, 0}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x5d3, 0xa87b, 0x553c, 0x1f26},
			[]Link{{0, 1, 10, 5}, {0, 2, 10, 5}, {0, 3, 15, 13}},
			[]uint16{0x553, 0xa87a, 0x553c, 0x1f26},
		},
		{
			"directed-cycle-23",
			[]uint16{0x3ab1, 0x37d4, 0x4072, 0x9edd},
			[]Link{{0, 1, 4, 11}, {1, 2, 9, 13}, {2, 0, 8, 8}, {2, 3, 12, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x422e, 0x18d0},
			[]Link{{1, 1, 11, 4}},
			[]uint16{0x422e, 0x10},
		},
		{
			"chain-back-25",
			[]uint16{0x1929, 0x4e46, 0xcfc0, 0xbf5a, 0xeabc},
			[]Link{{3, 4, 1, 0}, {2, 3, 1, 0}, {1, 2, 8, 0}, {0, 1, 11, 2}},
			[]uint16{0x1128, 0x4800, 0xc800, 0x135a, 0xeabc},
		},
		{
			"split-family-26",
			[]uint16{0x2523, 0xef20, 0x355, 0x88f, 0x12f, 0xa791},
			[]Link{{0, 1, 6, 13}, {2, 3, 10, 9}, {3, 4, 15, 12}},
			[]uint16{0x2522, 0xee20, 0x355, 0x88e, 0x127, 0xa791},
		},
		{
			"two-labels-27",
			[]uint16{0xede1, 0x57e1, 0xf463},
			[]Link{{0, 1, 0, 10}, {0, 1, 15, 0}, {1, 2, 7, 9}},
			[]uint16{0x561, 0x56e0, 0xe000},
		},
	}
	for _, r := range rows {
		for _, w := range []int{-1, 1, 2, 6} {
			p, e := Resolve(context.Background(), Book{r.initial, r.links}, w, nil)
			if e != nil || !slices.Equal(p, r.want) {
				t.Fatalf("%s width=%d: %x != %x, err %v", r.name, w, p, r.want, e)
			}
		}
		reversed := slices.Clone(r.links)
		slices.Reverse(reversed)
		got, e := Resolve(context.Background(), Book{r.initial, reversed}, 3, nil)
		if e != nil || !slices.Equal(got, r.want) {
			t.Fatalf("%s changed when graph edge presentation order changed", r.name)
		}
	}
}
