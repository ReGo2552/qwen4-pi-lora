package modesleeve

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
			[]uint16{0x729a, 0xbd5c},
			[]Link{{0, 1, 12, 8}},
			[]uint16{0x729a, 0x1554},
		},
		{
			"fork-1",
			[]uint16{0x5acf, 0x70cc, 0x877f, 0xf6d7},
			[]Link{{0, 1, 10, 12}, {0, 2, 2, 8}, {0, 3, 1, 6}},
			[]uint16{0x4f, 0x70cc, 0x877f, 0xf6d4},
		},
		{
			"directed-cycle-2",
			[]uint16{0x191b, 0x2547, 0x623a, 0xebfe},
			[]Link{{0, 1, 15, 12}, {1, 2, 2, 1}, {2, 0, 7, 4}, {2, 3, 6, 12}},
			[]uint16{0x1002, 0x6, 0x30, 0x842},
		},
		{
			"self-port-3",
			[]uint16{0x1d35, 0xa8fe},
			[]Link{{1, 1, 6, 0}},
			[]uint16{0x1d35, 0x40},
		},
		{
			"chain-back-4",
			[]uint16{0x8724, 0x9b45, 0xe3aa, 0xd168, 0x2fd6},
			[]Link{{3, 4, 6, 12}, {2, 3, 3, 8}, {1, 2, 8, 0}, {0, 1, 0, 13}},
			[]uint16{0x524, 0x9a40, 0x8102, 0x9028, 0x444},
		},
		{
			"split-family-5",
			[]uint16{0x7ed8, 0xdf69, 0xb5a3, 0x3b82, 0xdce7, 0x587},
			[]Link{{0, 1, 4, 6}, {2, 3, 10, 2}, {3, 4, 11, 6}},
			[]uint16{0x18, 0x5100, 0x0, 0x0, 0x0, 0x587},
		},
		{
			"two-labels-6",
			[]uint16{0x4db7, 0x9fb3, 0xde32},
			[]Link{{0, 1, 8, 4}, {0, 1, 2, 12}, {1, 2, 3, 9}},
			[]uint16{0x1b7, 0xda3, 0xde32},
		},
		{
			"one-link-7",
			[]uint16{0xf9ea, 0x5bf},
			[]Link{{0, 1, 3, 8}},
			[]uint16{0xf9ea, 0x4aa},
		},
		{
			"fork-8",
			[]uint16{0xb99b, 0x78ce, 0x9b8b, 0x6eb1},
			[]Link{{0, 1, 15, 4}, {0, 2, 8, 11}, {0, 3, 4, 0}},
			[]uint16{0xb, 0x78ce, 0x9b88, 0x6eb1},
		},
		{
			"directed-cycle-9",
			[]uint16{0x820f, 0x1230, 0xc895, 0xa750},
			[]Link{{0, 1, 9, 12}, {1, 2, 2, 8}, {2, 0, 0, 9}, {2, 3, 6, 2}},
			[]uint16{0x8208, 0x220, 0x4, 0x8240},
		},
		{
			"self-port-10",
			[]uint16{0x1dd2, 0x0},
			[]Link{{1, 1, 11, 12}},
			[]uint16{0x1dd2, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x4767, 0xa276, 0xf80e, 0x603b, 0x77c6},
			[]Link{{3, 4, 12, 9}, {2, 3, 13, 7}, {1, 2, 8, 4}, {0, 1, 10, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0xe80b, 0x4b2, 0x60b6, 0xe010, 0xe43d, 0xb7ce},
			[]Link{{0, 1, 6, 0}, {2, 3, 14, 13}, {3, 4, 13, 0}},
			[]uint16{0xb, 0x4b2, 0x20b6, 0x4010, 0x2008, 0xb7ce},
		},
		{
			"two-labels-13",
			[]uint16{0x1687, 0x59df, 0x266a},
			[]Link{{0, 1, 12, 4}, {0, 1, 12, 0}, {1, 2, 0, 1}},
			[]uint16{0x1687, 0x1117, 0x266a},
		},
		{
			"one-link-14",
			[]uint16{0x5960, 0x2b4f},
			[]Link{{0, 1, 15, 15}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-15",
			[]uint16{0x4595, 0x8852, 0xdca6, 0x3c46},
			[]Link{{0, 1, 11, 12}, {0, 2, 3, 4}, {0, 3, 0, 13}},
			[]uint16{0x405, 0x8852, 0xdca6, 0x3c46},
		},
		{
			"directed-cycle-16",
			[]uint16{0x3c2a, 0x8128, 0x55af, 0x71f6},
			[]Link{{0, 1, 13, 0}, {1, 2, 1, 8}, {2, 0, 7, 9}, {2, 3, 14, 0}},
			[]uint16{0x8, 0x20, 0x2, 0x5154},
		},
		{
			"self-port-17",
			[]uint16{0x40f1, 0x9bdc},
			[]Link{{1, 1, 7, 0}},
			[]uint16{0x40f1, 0x88},
		},
		{
			"chain-back-18",
			[]uint16{0xf5e3, 0xfbc8, 0x663a, 0x1b1, 0xa26b},
			[]Link{{3, 4, 13, 0}, {2, 3, 0, 12}, {1, 2, 13, 4}, {0, 1, 13, 0}},
			[]uint16{0xf5e3, 0xfbc8, 0x223a, 0x131, 0xa26b},
		},
		{
			"split-family-19",
			[]uint16{0xae39, 0x19ef, 0x8273, 0x7463, 0x4fed, 0xf284},
			[]Link{{0, 1, 5, 12}, {2, 3, 6, 6}, {3, 4, 3, 12}},
			[]uint16{0xae39, 0x19ef, 0x23, 0x7460, 0x4608, 0xf284},
		},
		{
			"two-labels-20",
			[]uint16{0xa974, 0x6742, 0x5896},
			[]Link{{0, 1, 2, 0}, {0, 1, 12, 0}, {1, 2, 13, 10}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x33e8, 0x0},
			[]Link{{0, 1, 5, 12}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xf015, 0x62bb, 0xdf79, 0x2388},
			[]Link{{0, 1, 3, 8}, {0, 2, 4, 8}, {0, 3, 0, 13}},
			[]uint16{0x1005, 0x62bb, 0xdf79, 0x2388},
		},
		{
			"directed-cycle-23",
			[]uint16{0xdb43, 0x1a9f, 0x4343, 0x6949},
			[]Link{{0, 1, 9, 5}, {1, 2, 13, 14}, {2, 0, 5, 1}, {2, 3, 5, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x7a4b, 0xcd6c},
			[]Link{{1, 1, 10, 0}},
			[]uint16{0x7a4b, 0x400},
		},
		{
			"chain-back-25",
			[]uint16{0xd532, 0xfd40, 0x5cc, 0xebb3, 0x796d},
			[]Link{{3, 4, 4, 9}, {2, 3, 3, 0}, {1, 2, 3, 0}, {0, 1, 10, 8}},
			[]uint16{0xd532, 0xd540, 0x8, 0x80, 0x1000},
		},
		{
			"split-family-26",
			[]uint16{0xbea8, 0xeb3e, 0xf976, 0xb1a, 0x59a2, 0x1496},
			[]Link{{0, 1, 12, 13}, {2, 3, 7, 1}, {3, 4, 13, 5}},
			[]uint16{0x8, 0x110, 0x6, 0x18, 0x120, 0x1496},
		},
		{
			"two-labels-27",
			[]uint16{0xbe28, 0xec06, 0xda2e},
			[]Link{{0, 1, 13, 4}, {0, 1, 13, 12}, {1, 2, 2, 4}},
			[]uint16{0xbe28, 0x2006, 0x5824},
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
