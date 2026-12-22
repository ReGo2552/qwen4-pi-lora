package milelatch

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
			[]uint16{0x9c2b, 0x7f49},
			[]Link{{0, 1, 4, 8}},
			[]uint16{0x9c0b, 0x140},
		},
		{
			"fork-1",
			[]uint16{0x7358, 0xaee2, 0xe8c2, 0x2372},
			[]Link{{0, 1, 6, 2}, {0, 2, 12, 15}, {0, 3, 2, 1}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-2",
			[]uint16{0xd8b0, 0x4c56, 0x4205, 0x71f0},
			[]Link{{0, 1, 14, 12}, {1, 2, 3, 4}, {2, 0, 10, 10}, {2, 3, 12, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x5097, 0x5e28},
			[]Link{{1, 1, 7, 6}},
			[]uint16{0x5097, 0x0},
		},
		{
			"chain-back-4",
			[]uint16{0x8877, 0x80fb, 0x93e1, 0x480e, 0xd05b},
			[]Link{{3, 4, 14, 1}, {2, 3, 0, 7}, {1, 2, 12, 2}, {0, 1, 0, 8}},
			[]uint16{0x8801, 0xf8, 0x8001, 0xc, 0x8003},
		},
		{
			"split-family-5",
			[]uint16{0x60e6, 0x73c, 0x5b38, 0x6fa3, 0x9b7e, 0xd19f},
			[]Link{{0, 1, 1, 4}, {2, 3, 2, 8}, {3, 4, 0, 1}},
			[]uint16{0x60e2, 0x1c, 0x5a00, 0x1a0, 0x2, 0xd19f},
		},
		{
			"two-labels-6",
			[]uint16{0x5cb6, 0x7bb9, 0x470e},
			[]Link{{0, 1, 3, 12}, {0, 1, 15, 1}, {1, 2, 2, 9}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-7",
			[]uint16{0xc958, 0x9873},
			[]Link{{0, 1, 5, 1}},
			[]uint16{0x18, 0x9843},
		},
		{
			"fork-8",
			[]uint16{0x4409, 0x795b, 0xcba5, 0xa755},
			[]Link{{0, 1, 9, 4}, {0, 2, 6, 12}, {0, 3, 3, 2}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xafeb, 0xfa19, 0xbc3f, 0x19ff},
			[]Link{{0, 1, 13, 6}, {1, 2, 6, 12}, {2, 0, 10, 6}, {2, 3, 12, 8}},
			[]uint16{0x2800, 0xc019, 0x400, 0x1ff},
		},
		{
			"self-port-10",
			[]uint16{0xe8f, 0x0},
			[]Link{{1, 1, 12, 12}},
			[]uint16{0xe8f, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x4f4a, 0xc139, 0xe6c0, 0xa961, 0x8d67},
			[]Link{{3, 4, 11, 10}, {2, 3, 13, 9}, {1, 2, 11, 12}, {0, 1, 13, 0}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0xe679, 0x2c09, 0x4919, 0x7ba7, 0x668e, 0x8c27},
			[]Link{{0, 1, 8, 13}, {2, 3, 0, 13}, {3, 4, 10, 7}},
			[]uint16{0xc079, 0x2c00, 0x4001, 0x300, 0x608e, 0x8c27},
		},
		{
			"two-labels-13",
			[]uint16{0x6ee5, 0x89bb, 0xe7f1},
			[]Link{{0, 1, 6, 2}, {0, 1, 6, 11}, {1, 2, 2, 8}},
			[]uint16{0x60, 0x800, 0x1f0},
		},
		{
			"one-link-14",
			[]uint16{0x70f2, 0xe250},
			[]Link{{0, 1, 7, 5}},
			[]uint16{0xc0, 0xe210},
		},
		{
			"fork-15",
			[]uint16{0x5283, 0x2a6c, 0x92b9, 0x2308},
			[]Link{{0, 1, 1, 10}, {0, 2, 15, 11}, {0, 3, 1, 7}},
			[]uint16{0x5000, 0x26c, 0x2b9, 0x8},
		},
		{
			"directed-cycle-16",
			[]uint16{0xf52c, 0x8d89, 0x47fc, 0x674},
			[]Link{{0, 1, 5, 2}, {1, 2, 2, 8}, {2, 0, 1, 5}, {2, 3, 12, 2}},
			[]uint16{0x28, 0x8c01, 0x1c0, 0x4},
		},
		{
			"self-port-17",
			[]uint16{0xb5c4, 0x4317},
			[]Link{{1, 1, 14, 15}},
			[]uint16{0xb5c4, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x56a2, 0x8e70, 0xe7f1, 0x9233, 0x9a77},
			[]Link{{3, 4, 1, 6}, {2, 3, 14, 12}, {1, 2, 12, 2}, {0, 1, 8, 2}},
			[]uint16{0xa0, 0xe00, 0x6000, 0x9203, 0x74},
		},
		{
			"split-family-19",
			[]uint16{0x77c7, 0x4a2f, 0x5f44, 0x64e5, 0x958d, 0xb969},
			[]Link{{0, 1, 14, 7}, {2, 3, 14, 11}, {3, 4, 0, 15}},
			[]uint16{0x7700, 0x2f, 0x5000, 0x1, 0x958c, 0xb969},
		},
		{
			"two-labels-20",
			[]uint16{0x1c1a, 0x3b69, 0x601a},
			[]Link{{0, 1, 14, 0}, {0, 1, 10, 6}, {1, 2, 7, 6}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x8890, 0x0},
			[]Link{{0, 1, 15, 5}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xdb3, 0x6e07, 0x2755, 0x23d7},
			[]Link{{0, 1, 13, 3}, {0, 2, 7, 6}, {0, 3, 0, 10}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-23",
			[]uint16{0xeec4, 0x87f5, 0x7a30, 0x4d1d},
			[]Link{{0, 1, 2, 6}, {1, 2, 14, 15}, {2, 0, 1, 13}, {2, 3, 8, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x2d92, 0xc698},
			[]Link{{1, 1, 10, 8}},
			[]uint16{0x2d92, 0x0},
		},
		{
			"chain-back-25",
			[]uint16{0x4f9, 0xb32d, 0xaa09, 0xfdbc, 0xcf54},
			[]Link{{3, 4, 6, 12}, {2, 3, 1, 6}, {1, 2, 5, 12}, {0, 1, 8, 0}},
			[]uint16{0xf8, 0xa001, 0xa00, 0x3c, 0xf00},
		},
		{
			"split-family-26",
			[]uint16{0xbadb, 0x32b0, 0x6604, 0x9aea, 0x1bf0, 0x7429},
			[]Link{{0, 1, 14, 5}, {2, 3, 10, 8}, {3, 4, 6, 5}},
			[]uint16{0x3ac0, 0x30, 0x600, 0x40, 0x1bb0, 0x7429},
		},
		{
			"two-labels-27",
			[]uint16{0xf712, 0xd293, 0xf5e6},
			[]Link{{0, 1, 12, 8}, {0, 1, 12, 4}, {1, 2, 15, 8}},
			[]uint16{0x1600, 0xc000, 0x1e6},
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
