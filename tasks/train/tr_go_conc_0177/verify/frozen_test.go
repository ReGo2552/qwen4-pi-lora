package calmrotor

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
			[]uint16{0x6486, 0x46f9},
			[]Link{{0, 1, 7, 13}},
			[]uint16{0x6486, 0x610},
		},
		{
			"fork-1",
			[]uint16{0xdfd6, 0x6bf2, 0x2d1d, 0xe629},
			[]Link{{0, 1, 3, 1}, {0, 2, 3, 5}, {0, 3, 10, 6}},
			[]uint16{0xdfd6, 0x312, 0x514, 0xe628},
		},
		{
			"directed-cycle-2",
			[]uint16{0xd8f, 0xd068, 0xa11b, 0xae40},
			[]Link{{0, 1, 6, 9}, {1, 2, 11, 1}, {2, 0, 7, 4}, {2, 3, 13, 13}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x140e, 0xfaeb},
			[]Link{{1, 1, 8, 4}},
			[]uint16{0x140e, 0xfaeb},
		},
		{
			"chain-back-4",
			[]uint16{0xaed2, 0xb33e, 0x52fe, 0x47ef, 0x8e25},
			[]Link{{3, 4, 1, 14}, {2, 3, 3, 1}, {1, 2, 13, 9}, {0, 1, 6, 13}},
			[]uint16{0xaed2, 0x3336, 0x527e, 0x302, 0xe20},
		},
		{
			"split-family-5",
			[]uint16{0x46c5, 0x1766, 0x1be6, 0x5aec, 0xf5bd, 0xb201},
			[]Link{{0, 1, 11, 9}, {2, 3, 3, 9}, {3, 4, 5, 1}},
			[]uint16{0x46c5, 0x1706, 0x1be6, 0x1204, 0x1428, 0xb201},
		},
		{
			"two-labels-6",
			[]uint16{0xe690, 0x2cc4, 0x10b9},
			[]Link{{0, 1, 7, 14}, {0, 1, 11, 2}, {1, 2, 1, 9}},
			[]uint16{0xe690, 0xc00, 0x10a0},
		},
		{
			"one-link-7",
			[]uint16{0x3239, 0x171f},
			[]Link{{0, 1, 5, 3}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-8",
			[]uint16{0xcb36, 0x544e, 0x139e, 0xff5b},
			[]Link{{0, 1, 8, 13}, {0, 2, 15, 11}, {0, 3, 14, 9}},
			[]uint16{0x114, 0x1448, 0x80, 0x1712},
		},
		{
			"directed-cycle-9",
			[]uint16{0x7bd2, 0x7c1d, 0xa83f, 0x5cf5},
			[]Link{{0, 1, 11, 5}, {1, 2, 14, 3}, {2, 0, 15, 5}, {2, 3, 0, 5}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0xf4b6, 0x0},
			[]Link{{1, 1, 8, 4}},
			[]uint16{0xf4b6, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xd697, 0x7d7d, 0xeee7, 0x4f6, 0x4958},
			[]Link{{3, 4, 0, 12}, {2, 3, 4, 7}, {1, 2, 6, 15}, {0, 1, 11, 7}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x2c79, 0x7ea2, 0x362b, 0x47ed, 0x5154, 0x3a7b},
			[]Link{{0, 1, 6, 1}, {2, 3, 3, 5}, {3, 4, 14, 10}},
			[]uint16{0x2c79, 0x7622, 0x362b, 0x704, 0x5040, 0x3a7b},
		},
		{
			"two-labels-13",
			[]uint16{0x9ed4, 0xaa1e, 0x348d},
			[]Link{{0, 1, 0, 9}, {0, 1, 12, 9}, {1, 2, 1, 12}},
			[]uint16{0x1200, 0x2000, 0x400},
		},
		{
			"one-link-14",
			[]uint16{0x9f70, 0xb918},
			[]Link{{0, 1, 13, 10}},
			[]uint16{0x1f70, 0xb808},
		},
		{
			"fork-15",
			[]uint16{0x9d27, 0x7cde, 0x8fd1, 0x1540},
			[]Link{{0, 1, 13, 9}, {0, 2, 2, 10}, {0, 3, 15, 5}},
			[]uint16{0x1d27, 0x5cde, 0x8ec0, 0x1500},
		},
		{
			"directed-cycle-16",
			[]uint16{0xb509, 0x77f5, 0xc74b, 0x5eaf},
			[]Link{{0, 1, 9, 7}, {1, 2, 8, 5}, {2, 0, 0, 6}, {2, 3, 15, 10}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-17",
			[]uint16{0x6f90, 0x2040},
			[]Link{{1, 1, 8, 10}},
			[]uint16{0x6f90, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0xa8ab, 0x69dd, 0x707e, 0xffff, 0xdd46},
			[]Link{{3, 4, 8, 14}, {2, 3, 14, 5}, {1, 2, 7, 6}, {0, 1, 15, 14}},
			[]uint16{0xa8ab, 0x6848, 0x7060, 0x1776, 0xc800},
		},
		{
			"split-family-19",
			[]uint16{0x2511, 0x9e2e, 0xa89c, 0x48e5, 0x312, 0x720c},
			[]Link{{0, 1, 4, 10}, {2, 3, 3, 14}, {3, 4, 4, 4}},
			[]uint16{0x501, 0x9e28, 0x0, 0x0, 0x0, 0x720c},
		},
		{
			"two-labels-20",
			[]uint16{0x3284, 0xffc, 0x3e17},
			[]Link{{0, 1, 11, 0}, {0, 1, 10, 1}, {1, 2, 2, 3}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x564, 0x0},
			[]Link{{0, 1, 15, 8}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x1eda, 0xc659, 0xa6d1, 0xfefe},
			[]Link{{0, 1, 3, 14}, {0, 2, 11, 8}, {0, 3, 11, 1}},
			[]uint16{0x1450, 0x648, 0x1, 0x16},
		},
		{
			"directed-cycle-23",
			[]uint16{0x8343, 0x3b89, 0xb0cd, 0x46d3},
			[]Link{{0, 1, 1, 12}, {1, 2, 0, 1}, {2, 0, 5, 5}, {2, 3, 11, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x69d6, 0x43b3},
			[]Link{{1, 1, 14, 5}},
			[]uint16{0x69d6, 0x130},
		},
		{
			"chain-back-25",
			[]uint16{0x5143, 0x1e25, 0x77a4, 0x5619, 0xcb9d},
			[]Link{{3, 4, 6, 6}, {2, 3, 7, 14}, {1, 2, 2, 13}, {0, 1, 6, 2}},
			[]uint16{0x5141, 0x1e20, 0x7724, 0x5608, 0xca88},
		},
		{
			"split-family-26",
			[]uint16{0x33ae, 0x16ce, 0xb968, 0x4f46, 0x3340, 0x1978},
			[]Link{{0, 1, 2, 10}, {2, 3, 10, 11}, {3, 4, 11, 5}},
			[]uint16{0x3322, 0x16c8, 0x1100, 0x4800, 0x1300, 0x1978},
		},
		{
			"two-labels-27",
			[]uint16{0xd355, 0x1df, 0x5da3},
			[]Link{{0, 1, 4, 5}, {0, 1, 4, 5}, {1, 2, 15, 3}},
			[]uint16{0x15, 0x154, 0x4880},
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
