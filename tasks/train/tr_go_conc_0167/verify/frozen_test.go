package fontstacks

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
			[]uint16{0xcfce, 0xfff4},
			[]Link{{0, 1, 1, 13}},
			[]uint16{0xcfce, 0xfff4},
		},
		{
			"fork-1",
			[]uint16{0xcb08, 0x3750, 0x1193, 0xfb43},
			[]Link{{0, 1, 11, 5}, {0, 2, 10, 8}, {0, 3, 10, 12}},
			[]uint16{0xb08, 0x3210, 0x1193, 0xfb43},
		},
		{
			"directed-cycle-2",
			[]uint16{0xe06c, 0x3f82, 0x1ac, 0x813e},
			[]Link{{0, 1, 14, 3}, {1, 2, 12, 11}, {2, 0, 4, 0}, {2, 3, 10, 15}},
			[]uint16{0x24, 0x2482, 0x24, 0x120},
		},
		{
			"self-port-3",
			[]uint16{0xc529, 0xb73e},
			[]Link{{1, 1, 6, 12}},
			[]uint16{0xc529, 0xa536},
		},
		{
			"chain-back-4",
			[]uint16{0x8ad5, 0x81de, 0xbc2, 0xf275, 0x65b5},
			[]Link{{3, 4, 9, 3}, {2, 3, 4, 4}, {1, 2, 1, 4}, {0, 1, 2, 3}},
			[]uint16{0x8ad5, 0x81de, 0xbc2, 0xf275, 0x65b5},
		},
		{
			"split-family-5",
			[]uint16{0xe5d, 0x47d4, 0x8336, 0xf70a, 0xa4d1, 0xed56},
			[]Link{{0, 1, 3, 12}, {2, 3, 6, 14}, {3, 4, 14, 4}},
			[]uint16{0xe5d, 0x47d4, 0x8336, 0xf70a, 0xa4d1, 0xed56},
		},
		{
			"two-labels-6",
			[]uint16{0xe4ad, 0xe288, 0xe845},
			[]Link{{0, 1, 8, 4}, {0, 1, 13, 9}, {1, 2, 2, 9}},
			[]uint16{0xe4ad, 0xe288, 0xe845},
		},
		{
			"one-link-7",
			[]uint16{0xd6b7, 0x19be},
			[]Link{{0, 1, 6, 6}},
			[]uint16{0xd6b7, 0x19be},
		},
		{
			"fork-8",
			[]uint16{0x6f75, 0x46fa, 0x1666, 0x36d2},
			[]Link{{0, 1, 11, 5}, {0, 2, 7, 12}, {0, 3, 9, 11}},
			[]uint16{0x6564, 0x44ba, 0x1666, 0x36d2},
		},
		{
			"directed-cycle-9",
			[]uint16{0xc708, 0xd955, 0x741c, 0xab3a},
			[]Link{{0, 1, 0, 13}, {1, 2, 0, 14}, {2, 0, 6, 9}, {2, 3, 9, 14}},
			[]uint16{0xc708, 0xd955, 0x741c, 0xab3a},
		},
		{
			"self-port-10",
			[]uint16{0xe8b9, 0x0},
			[]Link{{1, 1, 11, 4}},
			[]uint16{0xe8b9, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xe030, 0xc83c, 0x79c0, 0xaf69, 0x9b18},
			[]Link{{3, 4, 15, 3}, {2, 3, 14, 3}, {1, 2, 0, 5}, {0, 1, 11, 3}},
			[]uint16{0xe030, 0x4800, 0x4800, 0xaf69, 0x9b18},
		},
		{
			"split-family-12",
			[]uint16{0xf5ce, 0xc2eb, 0xfeab, 0xccc4, 0xd526, 0xa13e},
			[]Link{{0, 1, 15, 9}, {2, 3, 12, 12}, {3, 4, 0, 11}},
			[]uint16{0xf5ce, 0xc2eb, 0xfeab, 0xccc4, 0xd524, 0xa13e},
		},
		{
			"two-labels-13",
			[]uint16{0x69fb, 0xf3e8, 0x8ebb},
			[]Link{{0, 1, 5, 9}, {0, 1, 11, 7}, {1, 2, 9, 7}},
			[]uint16{0x69fb, 0xf3e8, 0x8ebb},
		},
		{
			"one-link-14",
			[]uint16{0x5955, 0x453f},
			[]Link{{0, 1, 10, 13}},
			[]uint16{0x5955, 0x453f},
		},
		{
			"fork-15",
			[]uint16{0x343f, 0x3ab6, 0x8df9, 0xba6c},
			[]Link{{0, 1, 3, 3}, {0, 2, 3, 1}, {0, 3, 2, 14}},
			[]uint16{0x343f, 0x3ab6, 0x8df9, 0xba6c},
		},
		{
			"directed-cycle-16",
			[]uint16{0xf876, 0xca41, 0x2525, 0xeb28},
			[]Link{{0, 1, 7, 14}, {1, 2, 12, 13}, {2, 0, 3, 3}, {2, 3, 3, 14}},
			[]uint16{0xf876, 0xca41, 0x2525, 0xeb28},
		},
		{
			"self-port-17",
			[]uint16{0xe82b, 0x190f},
			[]Link{{1, 1, 15, 3}},
			[]uint16{0xe82b, 0x190f},
		},
		{
			"chain-back-18",
			[]uint16{0x8625, 0xa232, 0xd8ed, 0xa696, 0x36b4},
			[]Link{{3, 4, 8, 8}, {2, 3, 4, 14}, {1, 2, 8, 11}, {0, 1, 14, 8}},
			[]uint16{0x8625, 0xa232, 0xd8e9, 0xa696, 0x36b4},
		},
		{
			"split-family-19",
			[]uint16{0x6583, 0x9899, 0xe13d, 0x4e21, 0xd338, 0x983b},
			[]Link{{0, 1, 4, 14}, {2, 3, 8, 9}, {3, 4, 10, 1}},
			[]uint16{0x6583, 0x9899, 0xe13d, 0x4e21, 0xd338, 0x983b},
		},
		{
			"two-labels-20",
			[]uint16{0x437c, 0x53a5, 0x4abe},
			[]Link{{0, 1, 7, 14}, {0, 1, 15, 3}, {1, 2, 12, 11}},
			[]uint16{0x437c, 0x53a5, 0x4abe},
		},
		{
			"one-link-21",
			[]uint16{0x3da5, 0x0},
			[]Link{{0, 1, 2, 2}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x67b8, 0x735f, 0xde00, 0x6f10},
			[]Link{{0, 1, 12, 9}, {0, 2, 4, 13}, {0, 3, 12, 2}},
			[]uint16{0x67b8, 0x735f, 0xde00, 0x6f10},
		},
		{
			"directed-cycle-23",
			[]uint16{0xcdc0, 0x9131, 0x8e92, 0x311c},
			[]Link{{0, 1, 0, 9}, {1, 2, 14, 7}, {2, 0, 15, 0}, {2, 3, 4, 9}},
			[]uint16{0x8900, 0x9131, 0x8082, 0x311c},
		},
		{
			"self-port-24",
			[]uint16{0xe4fa, 0x7353},
			[]Link{{1, 1, 14, 7}},
			[]uint16{0xe4fa, 0x6113},
		},
		{
			"chain-back-25",
			[]uint16{0xbb25, 0xa2a1, 0x9634, 0x23ae, 0x4b35},
			[]Link{{3, 4, 6, 8}, {2, 3, 14, 14}, {1, 2, 12, 14}, {0, 1, 3, 3}},
			[]uint16{0xbb25, 0xa2a1, 0x9634, 0x23ae, 0x4b35},
		},
		{
			"split-family-26",
			[]uint16{0x2c69, 0xa184, 0xd1bb, 0xac12, 0x1f0f, 0x729b},
			[]Link{{0, 1, 6, 10}, {2, 3, 10, 9}, {3, 4, 1, 10}},
			[]uint16{0x2000, 0x80, 0xd1bb, 0x2012, 0x904, 0x729b},
		},
		{
			"two-labels-27",
			[]uint16{0xf828, 0x9fe9, 0x62fe},
			[]Link{{0, 1, 13, 0}, {0, 1, 13, 10}, {1, 2, 6, 15}},
			[]uint16{0x3808, 0xac0, 0x6240},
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
