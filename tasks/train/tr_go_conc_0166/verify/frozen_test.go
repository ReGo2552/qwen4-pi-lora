package tramcards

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
			[]uint16{0xa761, 0xe47},
			[]Link{{0, 1, 5, 14}},
			[]uint16{0xa761, 0xe47},
		},
		{
			"fork-1",
			[]uint16{0xd6ae, 0x3ff9, 0x5c02, 0x146e},
			[]Link{{0, 1, 0, 12}, {0, 2, 8, 9}, {0, 3, 4, 13}},
			[]uint16{0xd2ae, 0x3ff9, 0x5c02, 0x146e},
		},
		{
			"directed-cycle-2",
			[]uint16{0x3f80, 0x8202, 0x26df, 0x5472},
			[]Link{{0, 1, 2, 3}, {1, 2, 0, 1}, {2, 0, 7, 14}, {2, 3, 0, 2}},
			[]uint16{0x3c80, 0x8202, 0x607, 0x1412},
		},
		{
			"self-port-3",
			[]uint16{0xa9de, 0x1299},
			[]Link{{1, 1, 0, 3}},
			[]uint16{0xa9de, 0x1299},
		},
		{
			"chain-back-4",
			[]uint16{0x7e6f, 0xb752, 0x34a2, 0x73df, 0xa63e},
			[]Link{{3, 4, 10, 15}, {2, 3, 0, 2}, {1, 2, 0, 5}, {0, 1, 0, 6}},
			[]uint16{0x7e6f, 0xb752, 0x34a2, 0x73ce, 0xa63e},
		},
		{
			"split-family-5",
			[]uint16{0x4888, 0xbdad, 0x7757, 0xf022, 0x87dd, 0x6544},
			[]Link{{0, 1, 11, 11}, {2, 3, 6, 8}, {3, 4, 0, 10}},
			[]uint16{0x4888, 0xbdad, 0x7757, 0xf022, 0x87dd, 0x6544},
		},
		{
			"two-labels-6",
			[]uint16{0xfe3f, 0x23a1, 0xf51e},
			[]Link{{0, 1, 0, 11}, {0, 1, 1, 5}, {1, 2, 5, 10}},
			[]uint16{0xfe3f, 0x23a1, 0xf51e},
		},
		{
			"one-link-7",
			[]uint16{0xb6ca, 0xaa1a},
			[]Link{{0, 1, 0, 2}},
			[]uint16{0xb68a, 0xaa1a},
		},
		{
			"fork-8",
			[]uint16{0x3d9, 0x283b, 0x8a85, 0xfe6b},
			[]Link{{0, 1, 6, 11}, {0, 2, 0, 15}, {0, 3, 7, 4}},
			[]uint16{0x3d9, 0x283b, 0x8a85, 0xfe0b},
		},
		{
			"directed-cycle-9",
			[]uint16{0x7a69, 0x59da, 0x7e8d, 0x59b},
			[]Link{{0, 1, 11, 6}, {1, 2, 1, 15}, {2, 0, 1, 0}, {2, 3, 0, 10}},
			[]uint16{0x7808, 0x59c2, 0x3c04, 0x59b},
		},
		{
			"self-port-10",
			[]uint16{0xd50, 0x0},
			[]Link{{1, 1, 0, 8}},
			[]uint16{0xd50, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xe481, 0xf07c, 0xe68a, 0x6c, 0x5981},
			[]Link{{3, 4, 9, 3}, {2, 3, 15, 9}, {1, 2, 1, 10}, {0, 1, 15, 5}},
			[]uint16{0xe081, 0xf040, 0x88, 0x44, 0x5801},
		},
		{
			"split-family-12",
			[]uint16{0xd5e6, 0x5deb, 0x74f0, 0xb81e, 0x6401, 0x281},
			[]Link{{0, 1, 7, 5}, {2, 3, 14, 2}, {3, 4, 1, 13}},
			[]uint16{0xd5e6, 0x5deb, 0x7070, 0x381c, 0x6401, 0x281},
		},
		{
			"two-labels-13",
			[]uint16{0xbfc3, 0xfe8c, 0xef23},
			[]Link{{0, 1, 3, 9}, {0, 1, 6, 3}, {1, 2, 5, 5}},
			[]uint16{0xbfc3, 0xf68c, 0xef23},
		},
		{
			"one-link-14",
			[]uint16{0x917c, 0x5c56},
			[]Link{{0, 1, 11, 7}},
			[]uint16{0x917c, 0x5c56},
		},
		{
			"fork-15",
			[]uint16{0xb70a, 0x62b5, 0xbf16, 0x27cd},
			[]Link{{0, 1, 10, 3}, {0, 2, 8, 9}, {0, 3, 9, 5}},
			[]uint16{0xb70a, 0x62b5, 0xbf16, 0x27cd},
		},
		{
			"directed-cycle-16",
			[]uint16{0x4de6, 0xda, 0xf12f, 0xde88},
			[]Link{{0, 1, 1, 11}, {1, 2, 5, 12}, {2, 0, 4, 5}, {2, 3, 10, 15}},
			[]uint16{0x4de6, 0xda, 0xf12f, 0xde88},
		},
		{
			"self-port-17",
			[]uint16{0xcb7f, 0x82a5},
			[]Link{{1, 1, 12, 4}},
			[]uint16{0xcb7f, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x77e, 0x4de1, 0x9f3e, 0xc927, 0xc2af},
			[]Link{{3, 4, 14, 13}, {2, 3, 2, 3}, {1, 2, 4, 11}, {0, 1, 13, 13}},
			[]uint16{0x74e, 0x41e1, 0x9f3e, 0x8927, 0xc28b},
		},
		{
			"split-family-19",
			[]uint16{0x64ae, 0x3cdc, 0x4ff1, 0x76dc, 0x4e89, 0x6f56},
			[]Link{{0, 1, 2, 12}, {2, 3, 10, 2}, {3, 4, 9, 13}},
			[]uint16{0x64ae, 0x3cdc, 0x4fd1, 0x56dc, 0x4e89, 0x6f56},
		},
		{
			"two-labels-20",
			[]uint16{0xb534, 0x9577, 0x11a8},
			[]Link{{0, 1, 5, 7}, {0, 1, 15, 9}, {1, 2, 13, 8}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0xbfbf, 0x0},
			[]Link{{0, 1, 6, 14}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xd3a2, 0x3ead, 0x63d2, 0x1742},
			[]Link{{0, 1, 0, 7}, {0, 2, 0, 15}, {0, 3, 2, 11}},
			[]uint16{0xd3a2, 0x3ead, 0x63d2, 0x1742},
		},
		{
			"directed-cycle-23",
			[]uint16{0xcea3, 0x5ee0, 0x7f9e, 0x1c5b},
			[]Link{{0, 1, 11, 4}, {1, 2, 2, 10}, {2, 0, 4, 10}, {2, 3, 8, 8}},
			[]uint16{0xce83, 0x5ee0, 0x7f9e, 0x1c5b},
		},
		{
			"self-port-24",
			[]uint16{0x3655, 0xd287},
			[]Link{{1, 1, 0, 12}},
			[]uint16{0x3655, 0xd287},
		},
		{
			"chain-back-25",
			[]uint16{0xf6b8, 0x6d85, 0x949c, 0x73b3, 0xe549},
			[]Link{{3, 4, 4, 1}, {2, 3, 7, 12}, {1, 2, 1, 8}, {0, 1, 3, 13}},
			[]uint16{0xf6b8, 0x6d85, 0x949c, 0x5332, 0x6549},
		},
		{
			"split-family-26",
			[]uint16{0x94fb, 0x6a72, 0xcabf, 0x9b1f, 0xc8a7, 0xd3c7},
			[]Link{{0, 1, 4, 1}, {2, 3, 5, 3}, {3, 4, 12, 7}},
			[]uint16{0x94f3, 0x4a72, 0xcabf, 0x9b1f, 0xc8a7, 0xd3c7},
		},
		{
			"two-labels-27",
			[]uint16{0x72ff, 0xc099, 0xa3cc},
			[]Link{{0, 1, 8, 7}, {0, 1, 13, 6}, {1, 2, 0, 2}},
			[]uint16{0x2ff, 0xc099, 0x83cc},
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
