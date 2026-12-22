package shelfweigh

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
			[]uint16{0x3a4c, 0x6b89},
			[]Link{{0, 1, 8, 8}},
			[]uint16{0x2a08, 0x2a08},
		},
		{
			"fork-1",
			[]uint16{0x1f3c, 0x3462, 0x7dce, 0x5535},
			[]Link{{0, 1, 8, 11}, {0, 2, 10, 5}, {0, 3, 7, 5}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-2",
			[]uint16{0xc214, 0x1809, 0x2962, 0xf733},
			[]Link{{0, 1, 8, 12}, {1, 2, 13, 5}, {2, 0, 14, 0}, {2, 3, 0, 0}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x6894, 0xfdfe},
			[]Link{{1, 1, 3, 3}},
			[]uint16{0x6894, 0xfdfe},
		},
		{
			"chain-back-4",
			[]uint16{0x1787, 0xd1a9, 0xaefc, 0xd0fd, 0x40b6},
			[]Link{{3, 4, 2, 8}, {2, 3, 3, 4}, {1, 2, 9, 9}, {0, 1, 8, 15}},
			[]uint16{0x200, 0x20, 0x20, 0x10, 0x2},
		},
		{
			"split-family-5",
			[]uint16{0x5705, 0xa459, 0xaa74, 0xb85, 0xefae, 0x583f},
			[]Link{{0, 1, 15, 9}, {2, 3, 5, 14}, {3, 4, 4, 12}},
			[]uint16{0x5, 0x9, 0x0, 0x0, 0x0, 0x583f},
		},
		{
			"two-labels-6",
			[]uint16{0x3d76, 0x7a90, 0xd689},
			[]Link{{0, 1, 5, 10}, {0, 1, 5, 10}, {1, 2, 8, 3}},
			[]uint16{0x2000, 0x80, 0x8000},
		},
		{
			"one-link-7",
			[]uint16{0x4f8f, 0xd777},
			[]Link{{0, 1, 6, 7}},
			[]uint16{0x4081, 0x1041},
		},
		{
			"fork-8",
			[]uint16{0xdfd, 0xad2d, 0x17c9, 0x5828},
			[]Link{{0, 1, 3, 8}, {0, 2, 15, 13}, {0, 3, 14, 1}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xb11c, 0xaf9b, 0x8d66, 0x9a38},
			[]Link{{0, 1, 13, 7}, {1, 2, 3, 13}, {2, 0, 13, 6}, {2, 3, 11, 1}},
			[]uint16{0x10, 0x80, 0x4, 0x1800},
		},
		{
			"self-port-10",
			[]uint16{0xe898, 0x0},
			[]Link{{1, 1, 7, 7}},
			[]uint16{0xe898, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xe53, 0x3dd5, 0x2c2b, 0x14d2, 0x67},
			[]Link{{3, 4, 6, 8}, {2, 3, 4, 1}, {1, 2, 14, 4}, {0, 1, 13, 2}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x1bcf, 0x72eb, 0x720, 0xbe8e, 0xe797, 0x62a0},
			[]Link{{0, 1, 5, 3}, {2, 3, 1, 7}, {3, 4, 11, 5}},
			[]uint16{0x347, 0x320b, 0x320, 0x6, 0x14, 0x62a0},
		},
		{
			"two-labels-13",
			[]uint16{0xd103, 0x62f1, 0x73ed},
			[]Link{{0, 1, 0, 0}, {0, 1, 5, 8}, {1, 2, 8, 6}},
			[]uint16{0x101, 0x21, 0x41},
		},
		{
			"one-link-14",
			[]uint16{0x320e, 0xd6ac},
			[]Link{{0, 1, 11, 4}},
			[]uint16{0xa, 0x84},
		},
		{
			"fork-15",
			[]uint16{0x8938, 0x7a78, 0x1704, 0x112b},
			[]Link{{0, 1, 14, 8}, {0, 2, 13, 13}, {0, 3, 0, 0}},
			[]uint16{0x100, 0x2000, 0x100, 0x120},
		},
		{
			"directed-cycle-16",
			[]uint16{0xc2f1, 0x2947, 0xd318, 0x69c2},
			[]Link{{0, 1, 5, 10}, {1, 2, 15, 8}, {2, 0, 14, 13}, {2, 3, 3, 8}},
			[]uint16{0x8000, 0x100, 0x4000, 0x40},
		},
		{
			"self-port-17",
			[]uint16{0x190e, 0x36e6},
			[]Link{{1, 1, 10, 4}},
			[]uint16{0x190e, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x9b6f, 0xb7db, 0x6bbb, 0xc286, 0xc12c},
			[]Link{{3, 4, 0, 0}, {2, 3, 10, 13}, {1, 2, 8, 6}, {0, 1, 6, 4}},
			[]uint16{0x20, 0x80, 0x200, 0x80, 0x20},
		},
		{
			"split-family-19",
			[]uint16{0x425e, 0xe79f, 0x6564, 0xbd8f, 0xa3ab, 0x8752},
			[]Link{{0, 1, 7, 14}, {2, 3, 6, 0}, {3, 4, 5, 6}},
			[]uint16{0x54, 0xe, 0x4, 0x800, 0x200, 0x8752},
		},
		{
			"two-labels-20",
			[]uint16{0xa409, 0x8c7f, 0x65b6},
			[]Link{{0, 1, 15, 13}, {0, 1, 12, 0}, {1, 2, 3, 5}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x8852, 0x0},
			[]Link{{0, 1, 0, 0}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xdeb3, 0x19b6, 0xced4, 0xcae5},
			[]Link{{0, 1, 4, 3}, {0, 2, 7, 4}, {0, 3, 3, 5}},
			[]uint16{0x200, 0x800, 0x4000, 0x40},
		},
		{
			"directed-cycle-23",
			[]uint16{0xb83b, 0xaad0, 0x4a38, 0xaa71},
			[]Link{{0, 1, 14, 0}, {1, 2, 0, 6}, {2, 0, 7, 8}, {2, 3, 15, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x277f, 0x5f8},
			[]Link{{1, 1, 3, 3}},
			[]uint16{0x277f, 0x5f8},
		},
		{
			"chain-back-25",
			[]uint16{0x659f, 0xaaf5, 0xfb9b, 0xc730, 0x61dc},
			[]Link{{3, 4, 1, 0}, {2, 3, 2, 7}, {1, 2, 4, 4}, {0, 1, 0, 0}},
			[]uint16{0x6000, 0x800, 0x800, 0x10, 0x1c0},
		},
		{
			"split-family-26",
			[]uint16{0xf4dd, 0x9c43, 0x1b12, 0xdd26, 0x2e6e, 0x91d1},
			[]Link{{0, 1, 11, 9}, {2, 3, 0, 6}, {3, 4, 12, 8}},
			[]uint16{0x401, 0x1001, 0x0, 0x0, 0x0, 0x91d1},
		},
		{
			"two-labels-27",
			[]uint16{0x23ad, 0x4b93, 0x4abe},
			[]Link{{0, 1, 9, 15}, {0, 1, 6, 10}, {1, 2, 15, 14}},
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
