package cardaperture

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
			[]uint16{0x91de, 0xb8a},
			[]Link{{0, 1, 15, 7}},
			[]uint16{0x98, 0x980},
		},
		{
			"fork-1",
			[]uint16{0x7bdc, 0x234a, 0x7941, 0x9b8e},
			[]Link{{0, 1, 11, 13}, {0, 2, 1, 5}, {0, 3, 2, 10}},
			[]uint16{0x84, 0x2100, 0x840, 0x8084},
		},
		{
			"directed-cycle-2",
			[]uint16{0xce7b, 0x713f, 0xb8d6, 0x6dfc},
			[]Link{{0, 1, 4, 11}, {1, 2, 15, 11}, {2, 0, 12, 4}, {2, 3, 12, 15}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x9762, 0x1b9a},
			[]Link{{1, 1, 14, 8}},
			[]uint16{0x9762, 0x1b9a},
		},
		{
			"chain-back-4",
			[]uint16{0x2c24, 0xc056, 0xf025, 0xcf1f, 0xa9f1},
			[]Link{{3, 4, 9, 2}, {2, 3, 11, 8}, {1, 2, 11, 13}, {0, 1, 14, 10}},
			[]uint16{0x4, 0x4, 0xa000, 0x105, 0x21a1},
		},
		{
			"split-family-5",
			[]uint16{0xeed5, 0xa610, 0x65b, 0x5f0a, 0x963c, 0xd98},
			[]Link{{0, 1, 5, 6}, {2, 3, 6, 14}, {3, 4, 2, 0}},
			[]uint16{0x8010, 0x8010, 0x8, 0x1000, 0x210, 0xd98},
		},
		{
			"two-labels-6",
			[]uint16{0x8bec, 0xf977, 0x5ebf},
			[]Link{{0, 1, 1, 3}, {0, 1, 15, 4}, {1, 2, 4, 0}},
			[]uint16{0xb84, 0xb840, 0x18b7},
		},
		{
			"one-link-7",
			[]uint16{0x34d9, 0xaac6},
			[]Link{{0, 1, 10, 5}},
			[]uint16{0xd9, 0xa240},
		},
		{
			"fork-8",
			[]uint16{0xc4ed, 0xdeaa, 0xfe30, 0xea50},
			[]Link{{0, 1, 14, 5}, {0, 2, 11, 5}, {0, 3, 5, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xc1d4, 0x365a, 0x5b5b, 0xbd50},
			[]Link{{0, 1, 9, 10}, {1, 2, 2, 10}, {2, 0, 4, 6}, {2, 3, 9, 6}},
			[]uint16{0xc0d4, 0x365a, 0x591a, 0x3c50},
		},
		{
			"self-port-10",
			[]uint16{0x3bc1, 0x0},
			[]Link{{1, 1, 0, 4}},
			[]uint16{0x3bc1, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x74ec, 0x44b3, 0xd1bc, 0x25a8, 0xa0ef},
			[]Link{{3, 4, 3, 14}, {2, 3, 7, 5}, {1, 2, 5, 13}, {0, 1, 2, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x5fca, 0xa336, 0x9659, 0xb1b2, 0xe08e, 0xf76e},
			[]Link{{0, 1, 15, 14}, {2, 3, 11, 0}, {3, 4, 11, 8}},
			[]uint16{0x5f4a, 0xa334, 0x9049, 0x31b2, 0xe08e, 0xf76e},
		},
		{
			"two-labels-13",
			[]uint16{0x7c39, 0xcddb, 0xa730},
			[]Link{{0, 1, 3, 12}, {0, 1, 10, 0}, {1, 2, 3, 1}},
			[]uint16{0x7439, 0x8db, 0xa720},
		},
		{
			"one-link-14",
			[]uint16{0x5d2, 0x315},
			[]Link{{0, 1, 9, 9}},
			[]uint16{0x52, 0x210},
		},
		{
			"fork-15",
			[]uint16{0x8e49, 0x9a52, 0xc09f, 0xa31f},
			[]Link{{0, 1, 7, 2}, {0, 2, 12, 4}, {0, 3, 4, 14}},
			[]uint16{0x8800, 0x8800, 0x13, 0x116},
		},
		{
			"directed-cycle-16",
			[]uint16{0x8505, 0xe13, 0xfc2a, 0xbeb4},
			[]Link{{0, 1, 1, 12}, {1, 2, 2, 0}, {2, 0, 1, 6}, {2, 3, 8, 14}},
			[]uint16{0x8505, 0xa12, 0x580a, 0xa4a4},
		},
		{
			"self-port-17",
			[]uint16{0x2882, 0xd4cd},
			[]Link{{1, 1, 1, 9}},
			[]uint16{0x2882, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x33d9, 0x7de9, 0xd970, 0x7bed, 0xb2c8},
			[]Link{{3, 4, 10, 4}, {2, 3, 15, 0}, {1, 2, 2, 10}, {0, 1, 5, 6}},
			[]uint16{0x3189, 0x7988, 0xd970, 0x7be5, 0xb2c8},
		},
		{
			"split-family-19",
			[]uint16{0x6f63, 0xfaf4, 0xe02b, 0xbfd9, 0xb15b, 0x29e6},
			[]Link{{0, 1, 9, 6}, {2, 3, 10, 8}, {3, 4, 9, 6}},
			[]uint16{0x6f63, 0xfaf4, 0xe02b, 0xbfd9, 0xb15b, 0x29e6},
		},
		{
			"two-labels-20",
			[]uint16{0x96bf, 0xb964, 0x388b},
			[]Link{{0, 1, 0, 5}, {0, 1, 3, 11}, {1, 2, 7, 11}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x3334, 0x0},
			[]Link{{0, 1, 2, 14}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xb52b, 0x8d06, 0xa4b5, 0x2bda},
			[]Link{{0, 1, 12, 8}, {0, 2, 2, 0}, {0, 3, 6, 2}},
			[]uint16{0x1000, 0x4, 0x10, 0x8},
		},
		{
			"directed-cycle-23",
			[]uint16{0xb91a, 0xfc18, 0xa895, 0x505d},
			[]Link{{0, 1, 14, 8}, {1, 2, 2, 11}, {2, 0, 9, 9}, {2, 3, 4, 9}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0xe071, 0xd68a},
			[]Link{{1, 1, 14, 12}},
			[]uint16{0xe071, 0xd68a},
		},
		{
			"chain-back-25",
			[]uint16{0xf579, 0x38e, 0x5fa6, 0x8baf, 0xd9b0},
			[]Link{{3, 4, 10, 15}, {2, 3, 3, 14}, {1, 2, 2, 10}, {0, 1, 9, 8}},
			[]uint16{0xf479, 0x38e, 0x5ea6, 0x3af, 0xd9b0},
		},
		{
			"split-family-26",
			[]uint16{0x95bc, 0x1003, 0x40a8, 0xfddc, 0xc5cd, 0x7523},
			[]Link{{0, 1, 0, 4}, {2, 3, 3, 1}, {3, 4, 4, 5}},
			[]uint16{0x1000, 0x1000, 0x0, 0x0, 0x0, 0x7523},
		},
		{
			"two-labels-27",
			[]uint16{0xe687, 0xe2db, 0xddbc},
			[]Link{{0, 1, 15, 6}, {0, 1, 15, 6}, {1, 2, 2, 12}},
			[]uint16{0xe687, 0xe25b, 0xddbc},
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
