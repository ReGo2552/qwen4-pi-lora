package reeddelays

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
			[]uint16{0xd939, 0xc73},
			[]Link{{0, 1, 14, 7}},
			[]uint16{0x939, 0xc73},
		},
		{
			"fork-1",
			[]uint16{0xbb91, 0x38c2, 0xd910, 0x8a79},
			[]Link{{0, 1, 5, 11}, {0, 2, 9, 7}, {0, 3, 15, 8}},
			[]uint16{0xb91, 0x38c2, 0xd910, 0x8a79},
		},
		{
			"directed-cycle-2",
			[]uint16{0x7881, 0xb56f, 0x204e, 0x8d4c},
			[]Link{{0, 1, 4, 6}, {1, 2, 4, 5}, {2, 0, 1, 15}, {2, 3, 12, 4}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x1749, 0xdc2b},
			[]Link{{1, 1, 3, 12}},
			[]uint16{0x1749, 0xdc2b},
		},
		{
			"chain-back-4",
			[]uint16{0x90ba, 0x623f, 0xa4ee, 0x2369, 0xc0c0},
			[]Link{{3, 4, 12, 2}, {2, 3, 15, 1}, {1, 2, 11, 5}, {0, 1, 10, 12}},
			[]uint16{0x3a, 0x3e, 0xee, 0x368, 0xc0c0},
		},
		{
			"split-family-5",
			[]uint16{0x60a9, 0x3f3d, 0x7562, 0x73ce, 0x8955, 0xfcf2},
			[]Link{{0, 1, 10, 3}, {2, 3, 3, 6}, {3, 4, 6, 8}},
			[]uint16{0x20a9, 0x3f3d, 0x162, 0x3ce, 0x8954, 0xfcf2},
		},
		{
			"two-labels-6",
			[]uint16{0xc9ed, 0x61f1, 0x9945},
			[]Link{{0, 1, 6, 14}, {0, 1, 12, 3}, {1, 2, 9, 7}},
			[]uint16{0x1ed, 0x1f1, 0x9945},
		},
		{
			"one-link-7",
			[]uint16{0xfb10, 0x9469},
			[]Link{{0, 1, 13, 8}},
			[]uint16{0xbb10, 0x9460},
		},
		{
			"fork-8",
			[]uint16{0x9b4, 0xf28d, 0xeb6a, 0xb0bf},
			[]Link{{0, 1, 7, 1}, {0, 2, 8, 6}, {0, 3, 0, 1}},
			[]uint16{0x4, 0x408c, 0xeb68, 0x4},
		},
		{
			"directed-cycle-9",
			[]uint16{0xf920, 0x208d, 0xca02, 0xa3e9},
			[]Link{{0, 1, 13, 13}, {1, 2, 8, 1}, {2, 0, 11, 1}, {2, 3, 5, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0xa2e0, 0x0},
			[]Link{{1, 1, 13, 13}},
			[]uint16{0xa2e0, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xa531, 0x7a2b, 0x92be, 0x43ee, 0x629c},
			[]Link{{3, 4, 9, 8}, {2, 3, 9, 4}, {1, 2, 0, 0}, {0, 1, 6, 8}},
			[]uint16{0x1, 0x3, 0x2, 0x43ee, 0x629c},
		},
		{
			"split-family-12",
			[]uint16{0x1aa7, 0xdad7, 0xee9c, 0x5131, 0x6eb8, 0xfe05},
			[]Link{{0, 1, 15, 11}, {2, 3, 11, 4}, {3, 4, 8, 2}},
			[]uint16{0x1aa7, 0xdad7, 0x4a9c, 0x4130, 0x4ab0, 0xfe05},
		},
		{
			"two-labels-13",
			[]uint16{0x6d9d, 0xff8f, 0x79a6},
			[]Link{{0, 1, 15, 9}, {0, 1, 14, 11}, {1, 2, 5, 2}},
			[]uint16{0x6d9d, 0x798f, 0x79a6},
		},
		{
			"one-link-14",
			[]uint16{0xe122, 0x6059},
			[]Link{{0, 1, 9, 12}},
			[]uint16{0x6122, 0x6058},
		},
		{
			"fork-15",
			[]uint16{0xf236, 0x5794, 0x6fab, 0x3ff0},
			[]Link{{0, 1, 10, 9}, {0, 2, 6, 0}, {0, 3, 1, 6}},
			[]uint16{0x236, 0x5794, 0x2baa, 0x2bf0},
		},
		{
			"directed-cycle-16",
			[]uint16{0xaf3f, 0x8ba4, 0xc5ff, 0x65e8},
			[]Link{{0, 1, 13, 9}, {1, 2, 15, 3}, {2, 0, 2, 9}, {2, 3, 4, 5}},
			[]uint16{0x13c, 0x1a4, 0x13c, 0x65e8},
		},
		{
			"self-port-17",
			[]uint16{0x8665, 0xaea4},
			[]Link{{1, 1, 9, 11}},
			[]uint16{0x8665, 0xaea4},
		},
		{
			"chain-back-18",
			[]uint16{0x911f, 0xd3ec, 0x6c51, 0x857d, 0x6454},
			[]Link{{3, 4, 4, 10}, {2, 3, 8, 15}, {1, 2, 9, 0}, {0, 1, 6, 15}},
			[]uint16{0x1f, 0x4c, 0x50, 0x570, 0x6450},
		},
		{
			"split-family-19",
			[]uint16{0x163a, 0x578d, 0x5fb9, 0xd900, 0x4de6, 0xe0c4},
			[]Link{{0, 1, 12, 6}, {2, 3, 14, 8}, {3, 4, 10, 15}},
			[]uint16{0x163a, 0x578c, 0x4fb9, 0x4900, 0x4d00, 0xe0c4},
		},
		{
			"two-labels-20",
			[]uint16{0x3322, 0xa466, 0x76bc},
			[]Link{{0, 1, 13, 1}, {0, 1, 13, 2}, {1, 2, 12, 9}},
			[]uint16{0x2022, 0x2466, 0x76bc},
		},
		{
			"one-link-21",
			[]uint16{0x9e62, 0x0},
			[]Link{{0, 1, 15, 6}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xcc17, 0xbb90, 0xa266, 0xf869},
			[]Link{{0, 1, 15, 8}, {0, 2, 8, 3}, {0, 3, 14, 7}},
			[]uint16{0x8017, 0xbb90, 0xa266, 0xf869},
		},
		{
			"directed-cycle-23",
			[]uint16{0x1470, 0xa9a7, 0xeb5d, 0x2686},
			[]Link{{0, 1, 0, 1}, {1, 2, 0, 0}, {2, 0, 12, 14}, {2, 3, 15, 4}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x6734, 0xd243},
			[]Link{{1, 1, 3, 7}},
			[]uint16{0x6734, 0xd243},
		},
		{
			"chain-back-25",
			[]uint16{0x4883, 0x2d90, 0x7c97, 0x972c, 0x2baa},
			[]Link{{3, 4, 0, 11}, {2, 3, 4, 5}, {1, 2, 9, 7}, {0, 1, 8, 4}},
			[]uint16{0x3, 0x10, 0x10, 0x220, 0xa20},
		},
		{
			"split-family-26",
			[]uint16{0xe189, 0xd181, 0x18fb, 0x1a61, 0x54e7, 0x8e07},
			[]Link{{0, 1, 2, 10}, {2, 3, 14, 9}, {3, 4, 12, 7}},
			[]uint16{0xc189, 0xd181, 0x18fb, 0x1a61, 0x54e7, 0x8e07},
		},
		{
			"two-labels-27",
			[]uint16{0x6204, 0xdefb, 0x6585},
			[]Link{{0, 1, 15, 5}, {0, 1, 14, 7}, {1, 2, 1, 1}},
			[]uint16{0x0, 0x0, 0x0},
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
