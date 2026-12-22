package stairflute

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
			[]uint16{0x6aee, 0xdb4a},
			[]Link{{0, 1, 5, 1}},
			[]uint16{0x6aee, 0x5b4a},
		},
		{
			"fork-1",
			[]uint16{0x5876, 0x8765, 0x69, 0xa51b},
			[]Link{{0, 1, 6, 5}, {0, 2, 2, 11}, {0, 3, 3, 3}},
			[]uint16{0x5800, 0x264, 0x68, 0xa000},
		},
		{
			"directed-cycle-2",
			[]uint16{0x5310, 0xda48, 0x8ffe, 0x44e2},
			[]Link{{0, 1, 15, 2}, {1, 2, 12, 8}, {2, 0, 14, 6}, {2, 3, 7, 15}},
			[]uint16{0x5200, 0x248, 0x116, 0x44e0},
		},
		{
			"self-port-3",
			[]uint16{0xaf26, 0xa96},
			[]Link{{1, 1, 14, 10}},
			[]uint16{0xaf26, 0x0},
		},
		{
			"chain-back-4",
			[]uint16{0xef7d, 0x4646, 0x548e, 0x8c67, 0x45e7},
			[]Link{{3, 4, 0, 10}, {2, 3, 4, 10}, {1, 2, 2, 14}, {0, 1, 1, 13}},
			[]uint16{0x2f7c, 0x4640, 0xe, 0x466, 0x566},
		},
		{
			"split-family-5",
			[]uint16{0x4ea2, 0x419e, 0x34c6, 0x235c, 0x285e, 0xc475},
			[]Link{{0, 1, 14, 3}, {2, 3, 15, 9}, {3, 4, 0, 5}},
			[]uint16{0x422, 0x4088, 0x1006, 0x2248, 0x5e, 0xc475},
		},
		{
			"two-labels-6",
			[]uint16{0xcfdf, 0x3242, 0x10a4},
			[]Link{{0, 1, 6, 0}, {0, 1, 10, 9}, {1, 2, 8, 15}},
			[]uint16{0x15, 0x42, 0xa0},
		},
		{
			"one-link-7",
			[]uint16{0xe8b6, 0xa74f},
			[]Link{{0, 1, 4, 10}},
			[]uint16{0x48b6, 0x234e},
		},
		{
			"fork-8",
			[]uint16{0x55c9, 0xd8ca, 0xf008, 0xda0c},
			[]Link{{0, 1, 1, 5}, {0, 2, 4, 13}, {0, 3, 10, 14}},
			[]uint16{0x40c0, 0x100a, 0x7008, 0x1208},
		},
		{
			"directed-cycle-9",
			[]uint16{0xf854, 0xabde, 0x486a, 0x2355},
			[]Link{{0, 1, 1, 7}, {1, 2, 9, 15}, {2, 0, 1, 3}, {2, 3, 5, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0xe1a2, 0x0},
			[]Link{{1, 1, 5, 1}},
			[]uint16{0xe1a2, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x901, 0x2ec1, 0xcb1, 0x9de7, 0x50e6},
			[]Link{{3, 4, 8, 13}, {2, 3, 14, 11}, {1, 2, 2, 6}, {0, 1, 4, 3}},
			[]uint16{0x100, 0x600, 0x800, 0x1060, 0x1060},
		},
		{
			"split-family-12",
			[]uint16{0x4579, 0xc82, 0x2f93, 0xf455, 0x7756, 0x4e2a},
			[]Link{{0, 1, 14, 3}, {2, 3, 13, 3}, {3, 4, 3, 0}},
			[]uint16{0x579, 0xc82, 0x111, 0x1454, 0x7440, 0x4e2a},
		},
		{
			"two-labels-13",
			[]uint16{0x7d97, 0xada1, 0x3130},
			[]Link{{0, 1, 15, 12}, {0, 1, 7, 6}, {1, 2, 11, 7}},
			[]uint16{0x517, 0xda0, 0x3030},
		},
		{
			"one-link-14",
			[]uint16{0x9db9, 0xb4c7},
			[]Link{{0, 1, 6, 13}},
			[]uint16{0x1db8, 0x34c6},
		},
		{
			"fork-15",
			[]uint16{0x5733, 0x459, 0x1c6c, 0xd4b},
			[]Link{{0, 1, 3, 7}, {0, 2, 5, 5}, {0, 3, 9, 2}},
			[]uint16{0x1620, 0x448, 0x46c, 0x54a},
		},
		{
			"directed-cycle-16",
			[]uint16{0xa65c, 0x81d4, 0x435a, 0xf1df},
			[]Link{{0, 1, 5, 10}, {1, 2, 0, 4}, {2, 0, 14, 12}, {2, 3, 10, 3}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-17",
			[]uint16{0x1751, 0xf279},
			[]Link{{1, 1, 9, 15}},
			[]uint16{0x1751, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0xd007, 0xb925, 0x6c2a, 0x9213, 0x1e1a},
			[]Link{{3, 4, 3, 4}, {2, 3, 13, 2}, {1, 2, 15, 12}, {0, 1, 3, 3}},
			[]uint16{0x1, 0x1104, 0x4c08, 0x1212, 0x1e1a},
		},
		{
			"split-family-19",
			[]uint16{0x6139, 0x2f09, 0x7b5b, 0xf0b9, 0x7e10, 0xe6f7},
			[]Link{{0, 1, 10, 0}, {2, 3, 1, 1}, {3, 4, 6, 3}},
			[]uint16{0x139, 0x2f08, 0x135a, 0x1038, 0x7800, 0xe6f7},
		},
		{
			"two-labels-20",
			[]uint16{0xddb0, 0x7d57, 0x6c0a},
			[]Link{{0, 1, 13, 2}, {0, 1, 1, 5}, {1, 2, 13, 2}},
			[]uint16{0x8a0, 0x1440, 0xa},
		},
		{
			"one-link-21",
			[]uint16{0xe85f, 0x0},
			[]Link{{0, 1, 3, 6}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xd896, 0xa30e, 0xc16a, 0x671c},
			[]Link{{0, 1, 11, 14}, {0, 2, 2, 4}, {0, 3, 15, 13}},
			[]uint16{0x1080, 0x20e, 0x4060, 0x6600},
		},
		{
			"directed-cycle-23",
			[]uint16{0xcf15, 0xb80f, 0x7b5d, 0xf4e9},
			[]Link{{0, 1, 4, 3}, {1, 2, 5, 14}, {2, 0, 8, 14}, {2, 3, 0, 5}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x62ee, 0xf527},
			[]Link{{1, 1, 13, 6}},
			[]uint16{0x62ee, 0x0},
		},
		{
			"chain-back-25",
			[]uint16{0x883a, 0x9031, 0x201b, 0x692a, 0x5bbc},
			[]Link{{3, 4, 12, 11}, {2, 3, 12, 7}, {1, 2, 12, 15}, {0, 1, 15, 5}},
			[]uint16{0x808, 0x1020, 0x2000, 0x4800, 0x1228},
		},
		{
			"split-family-26",
			[]uint16{0xf088, 0x4589, 0x5a97, 0x3de2, 0x6d0a, 0x9f61},
			[]Link{{0, 1, 8, 11}, {2, 3, 13, 11}, {3, 4, 11, 15}},
			[]uint16{0x6088, 0x508, 0x5a80, 0x1462, 0x6808, 0x9f61},
		},
		{
			"two-labels-27",
			[]uint16{0x614d, 0xebf5, 0x47d4},
			[]Link{{0, 1, 1, 2}, {0, 1, 6, 5}, {1, 2, 8, 2}},
			[]uint16{0x6040, 0x260, 0x114},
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
