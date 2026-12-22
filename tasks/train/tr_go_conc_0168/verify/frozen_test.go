package hollowcup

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
			[]uint16{0x9bab, 0xf8b3},
			[]Link{{0, 1, 0, 1}},
			[]uint16{0xbab, 0xf8b0},
		},
		{
			"fork-1",
			[]uint16{0x4032, 0xa54f, 0x46ed, 0x80a6},
			[]Link{{0, 1, 14, 5}, {0, 2, 9, 0}, {0, 3, 4, 2}},
			[]uint16{0x32, 0x8000, 0x46ec, 0x8000},
		},
		{
			"directed-cycle-2",
			[]uint16{0x5488, 0x1ccb, 0xca8e, 0x676},
			[]Link{{0, 1, 6, 3}, {1, 2, 2, 4}, {2, 0, 12, 6}, {2, 3, 15, 13}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x4842, 0xd964},
			[]Link{{1, 1, 15, 12}},
			[]uint16{0x4842, 0xd964},
		},
		{
			"chain-back-4",
			[]uint16{0xf2c1, 0x56f4, 0xd7dc, 0x5418, 0x6d63},
			[]Link{{3, 4, 12, 1}, {2, 3, 15, 12}, {1, 2, 0, 3}, {0, 1, 15, 9}},
			[]uint16{0x241, 0x674, 0x75c, 0x418, 0x6d00},
		},
		{
			"split-family-5",
			[]uint16{0x161b, 0xe99f, 0x4372, 0x3257, 0xd853, 0xc9ee},
			[]Link{{0, 1, 9, 11}, {2, 3, 7, 6}, {3, 4, 9, 11}},
			[]uint16{0x1b, 0xe900, 0x32, 0x44, 0xc800, 0xc9ee},
		},
		{
			"two-labels-6",
			[]uint16{0x2853, 0x8732, 0xaf7b},
			[]Link{{0, 1, 12, 1}, {0, 1, 15, 15}, {1, 2, 8, 12}},
			[]uint16{0x13, 0x330, 0x8c40},
		},
		{
			"one-link-7",
			[]uint16{0x946e, 0xb396},
			[]Link{{0, 1, 0, 14}},
			[]uint16{0x6e, 0xa200},
		},
		{
			"fork-8",
			[]uint16{0xa377, 0xd1, 0xc9a8, 0x7f6c},
			[]Link{{0, 1, 14, 12}, {0, 2, 12, 9}, {0, 3, 15, 10}},
			[]uint16{0x33, 0xc0, 0xc9a8, 0x7f60},
		},
		{
			"directed-cycle-9",
			[]uint16{0x1ef9, 0x1f1d, 0xb72d, 0x9cb2},
			[]Link{{0, 1, 10, 11}, {1, 2, 12, 10}, {2, 0, 14, 1}, {2, 3, 11, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0x8c2f, 0x0},
			[]Link{{1, 1, 9, 12}},
			[]uint16{0x8c2f, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x9451, 0x4c43, 0x2033, 0x3d34, 0xa60c},
			[]Link{{3, 4, 6, 9}, {2, 3, 14, 7}, {1, 2, 13, 10}, {0, 1, 3, 10}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0xa862, 0xc48f, 0x1c57, 0x5334, 0x3a96, 0xe6a2},
			[]Link{{0, 1, 15, 7}, {2, 3, 14, 15}, {3, 4, 12, 13}},
			[]uint16{0x862, 0xc480, 0x1, 0x4, 0x880, 0xe6a2},
		},
		{
			"two-labels-13",
			[]uint16{0x1d09, 0xcbf7, 0x7fd9},
			[]Link{{0, 1, 6, 14}, {0, 1, 9, 7}, {1, 2, 2, 4}},
			[]uint16{0x1, 0x100, 0x4000},
		},
		{
			"one-link-14",
			[]uint16{0x90c, 0x60e7},
			[]Link{{0, 1, 1, 12}},
			[]uint16{0x104, 0x6080},
		},
		{
			"fork-15",
			[]uint16{0x10db, 0xcbaf, 0xc96f, 0x8958},
			[]Link{{0, 1, 2, 0}, {0, 2, 14, 8}, {0, 3, 0, 6}},
			[]uint16{0x13, 0xc88c, 0xc800, 0x8958},
		},
		{
			"directed-cycle-16",
			[]uint16{0x7c8e, 0xbc8, 0xb8a9, 0xfae6},
			[]Link{{0, 1, 3, 14}, {1, 2, 0, 9}, {2, 0, 13, 9}, {2, 3, 4, 13}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-17",
			[]uint16{0xa3db, 0x20ee},
			[]Link{{1, 1, 2, 11}},
			[]uint16{0xa3db, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x47c, 0xfe93, 0x8641, 0xe897, 0xaddf},
			[]Link{{3, 4, 1, 13}, {2, 3, 8, 9}, {1, 2, 7, 6}, {0, 1, 4, 15}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-19",
			[]uint16{0x89a3, 0x6fa5, 0x720, 0xfb13, 0x69e7, 0x84f1},
			[]Link{{0, 1, 0, 12}, {2, 3, 15, 11}, {3, 4, 15, 10}},
			[]uint16{0x9a3, 0x6fa5, 0x0, 0x0, 0x0, 0x84f1},
		},
		{
			"two-labels-20",
			[]uint16{0x673b, 0xce88, 0xaf49},
			[]Link{{0, 1, 11, 13}, {0, 1, 2, 14}, {1, 2, 14, 7}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x1fa5, 0x0},
			[]Link{{0, 1, 8, 5}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xad15, 0x18df, 0x9a4a, 0x4be1},
			[]Link{{0, 1, 7, 5}, {0, 2, 12, 9}, {0, 3, 0, 15}},
			[]uint16{0x5, 0x800, 0x9a4a, 0x4be1},
		},
		{
			"directed-cycle-23",
			[]uint16{0xd5be, 0xc2ec, 0xed77, 0xdee1},
			[]Link{{0, 1, 14, 13}, {1, 2, 2, 11}, {2, 0, 8, 4}, {2, 3, 12, 1}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x9557, 0x79ef},
			[]Link{{1, 1, 12, 0}},
			[]uint16{0x9557, 0x79ef},
		},
		{
			"chain-back-25",
			[]uint16{0x7db6, 0xf70c, 0xbf89, 0x7c30, 0xa1b8},
			[]Link{{3, 4, 11, 13}, {2, 3, 6, 3}, {1, 2, 5, 4}, {0, 1, 1, 9}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-26",
			[]uint16{0x1f05, 0xb48, 0x3549, 0x8dc5, 0x91e1, 0x62b3},
			[]Link{{0, 1, 0, 2}, {2, 3, 2, 15}, {3, 4, 6, 5}},
			[]uint16{0x5, 0xb00, 0x1, 0xc4, 0x8000, 0x62b3},
		},
		{
			"two-labels-27",
			[]uint16{0xf33c, 0x3773, 0xbc4},
			[]Link{{0, 1, 0, 12}, {0, 1, 7, 12}, {1, 2, 5, 9}},
			[]uint16{0x110, 0x220, 0x880},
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
