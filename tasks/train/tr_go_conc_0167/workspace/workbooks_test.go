package fontstacks

import (
	"context"
	"fmt"
	"slices"
	"testing"
)

type example struct {
	label string
	marks []uint16
	links []Link
	want  []uint16
}

func TestWorkshopRelations(t *testing.T) {
	table := []example{
		{
			"one-link-0",
			[]uint16{0x3a95, 0xd61a},
			[]Link{{0, 1, 12, 1}},
			[]uint16{0x3a95, 0xd61a},
		},
		{
			"fork-1",
			[]uint16{0x52c6, 0xf781, 0xfd24, 0xc4ca},
			[]Link{{0, 1, 5, 3}, {0, 2, 1, 8}, {0, 3, 15, 3}},
			[]uint16{0x52c6, 0xf781, 0xfd24, 0xc4ca},
		},
		{
			"directed-cycle-2",
			[]uint16{0x1d08, 0x17a9, 0x2620, 0x4d77},
			[]Link{{0, 1, 2, 2}, {1, 2, 0, 2}, {2, 0, 13, 2}, {2, 3, 0, 11}},
			[]uint16{0x1d08, 0x17a9, 0x2620, 0x4d36},
		},
		{
			"self-port-3",
			[]uint16{0x72fb, 0xa2f2},
			[]Link{{1, 1, 7, 12}},
			[]uint16{0x72fb, 0xa2d2},
		},
		{
			"chain-back-4",
			[]uint16{0xa9f9, 0x5dac, 0x5a0, 0x7202, 0xfa1b},
			[]Link{{3, 4, 5, 13}, {2, 3, 10, 4}, {1, 2, 2, 8}, {0, 1, 5, 7}},
			[]uint16{0xa9f9, 0x5dac, 0x5a0, 0x7202, 0xfa1b},
		},
		{
			"split-family-5",
			[]uint16{0xa130, 0x58f, 0xcb05, 0xe06c, 0xaf9f, 0x18ad},
			[]Link{{0, 1, 12, 12}, {2, 3, 12, 1}, {3, 4, 1, 6}},
			[]uint16{0xa130, 0x58f, 0xca05, 0xe04c, 0xaf9d, 0x18ad},
		},
		{
			"two-labels-6",
			[]uint16{0x90c5, 0xaf36, 0x53f0},
			[]Link{{0, 1, 15, 9}, {0, 1, 10, 1}, {1, 2, 6, 7}},
			[]uint16{0x90c5, 0xaf36, 0x53f0},
		},
		{
			"one-link-7",
			[]uint16{0xbf35, 0x95cf},
			[]Link{{0, 1, 2, 9}},
			[]uint16{0xbf35, 0x95cf},
		},
		{
			"fork-8",
			[]uint16{0x5a5c, 0xc8b5, 0x2342, 0x99da},
			[]Link{{0, 1, 13, 12}, {0, 2, 11, 12}, {0, 3, 4, 0}},
			[]uint16{0x1858, 0xc8b5, 0x2342, 0x1858},
		},
		{
			"directed-cycle-9",
			[]uint16{0x24fb, 0x759f, 0xbbf9, 0xbeb8},
			[]Link{{0, 1, 10, 12}, {1, 2, 15, 3}, {2, 0, 7, 13}, {2, 3, 11, 12}},
			[]uint16{0x24fb, 0x759f, 0xbbf9, 0xbeb8},
		},
		{
			"self-port-10",
			[]uint16{0xf91f, 0x0},
			[]Link{{1, 1, 12, 2}},
			[]uint16{0xf91f, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xcd41, 0x9264, 0x2c20, 0xef5, 0x3936},
			[]Link{{3, 4, 11, 14}, {2, 3, 1, 1}, {1, 2, 4, 0}, {0, 1, 10, 7}},
			[]uint16{0x8041, 0x20, 0x20, 0xc04, 0x3936},
		},
		{
			"split-family-12",
			[]uint16{0x6acb, 0xd093, 0x8844, 0xc5a9, 0xa6b7, 0xa077},
			[]Link{{0, 1, 6, 2}, {2, 3, 14, 14}, {3, 4, 9, 4}},
			[]uint16{0x6acb, 0xd093, 0x8844, 0xc5a9, 0xa6b7, 0xa077},
		},
		{
			"two-labels-13",
			[]uint16{0xf574, 0x22ff, 0xef59},
			[]Link{{0, 1, 5, 11}, {0, 1, 0, 7}, {1, 2, 7, 13}},
			[]uint16{0xf574, 0x22ff, 0xef59},
		},
		{
			"one-link-14",
			[]uint16{0x60a4, 0x4cde},
			[]Link{{0, 1, 15, 15}},
			[]uint16{0x60a4, 0x4c82},
		},
		{
			"fork-15",
			[]uint16{0x4a8e, 0x40fd, 0x825d, 0x76e5},
			[]Link{{0, 1, 15, 8}, {0, 2, 14, 9}, {0, 3, 13, 3}},
			[]uint16{0x4a8e, 0x40fd, 0x825d, 0x76e5},
		},
		{
			"directed-cycle-16",
			[]uint16{0xbcf8, 0xec2e, 0xc296, 0x4aa},
			[]Link{{0, 1, 3, 9}, {1, 2, 10, 4}, {2, 0, 6, 8}, {2, 3, 8, 9}},
			[]uint16{0xbcf8, 0xec2e, 0xc296, 0x4aa},
		},
		{
			"self-port-17",
			[]uint16{0xd2c7, 0x13a3},
			[]Link{{1, 1, 8, 15}},
			[]uint16{0xd2c7, 0x13a3},
		},
		{
			"chain-back-18",
			[]uint16{0x5e2d, 0xe825, 0xd5ae, 0x522e, 0x738f},
			[]Link{{3, 4, 6, 9}, {2, 3, 3, 8}, {1, 2, 3, 9}, {0, 1, 0, 9}},
			[]uint16{0x5e2d, 0xe825, 0xd5ae, 0x522e, 0x738f},
		},
		{
			"split-family-19",
			[]uint16{0xbfb4, 0xc328, 0xe741, 0x1ec9, 0x5677, 0x9a1a},
			[]Link{{0, 1, 1, 3}, {2, 3, 8, 14}, {3, 4, 14, 2}},
			[]uint16{0xbfb4, 0xc328, 0xe741, 0x1ec9, 0x5677, 0x9a1a},
		},
		{
			"two-labels-20",
			[]uint16{0x10d0, 0x70c0, 0x58c0},
			[]Link{{0, 1, 10, 0}, {0, 1, 6, 5}, {1, 2, 8, 3}},
			[]uint16{0x80, 0x2000, 0x58c0},
		},
		{
			"one-link-21",
			[]uint16{0xa63, 0x0},
			[]Link{{0, 1, 4, 3}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x17fe, 0x8083, 0x57ba, 0xb11a},
			[]Link{{0, 1, 5, 12}, {0, 2, 5, 8}, {0, 3, 3, 3}},
			[]uint16{0x17fe, 0x8083, 0x57ba, 0xb11a},
		},
		{
			"directed-cycle-23",
			[]uint16{0xafe8, 0x34fc, 0x7dcb, 0xeee1},
			[]Link{{0, 1, 7, 9}, {1, 2, 9, 9}, {2, 0, 2, 8}, {2, 3, 12, 15}},
			[]uint16{0xafe8, 0x34fc, 0x6cc1, 0x6cc1},
		},
		{
			"self-port-24",
			[]uint16{0x3792, 0x3ee2},
			[]Link{{1, 1, 4, 5}},
			[]uint16{0x3792, 0x3ee2},
		},
		{
			"chain-back-25",
			[]uint16{0x6ea5, 0x1de8, 0xe1de, 0xf192, 0x9fd7},
			[]Link{{3, 4, 2, 13}, {2, 3, 12, 12}, {1, 2, 15, 3}, {0, 1, 4, 14}},
			[]uint16{0x6ea5, 0x1de8, 0xe1de, 0xf192, 0x9fd7},
		},
		{
			"split-family-26",
			[]uint16{0xdf1b, 0xf85a, 0xdc5e, 0xd237, 0xeb6b, 0x2408},
			[]Link{{0, 1, 1, 7}, {2, 3, 12, 15}, {3, 4, 2, 0}},
			[]uint16{0xdf1b, 0xf85a, 0xd014, 0xd014, 0x890a, 0x2408},
		},
		{
			"two-labels-27",
			[]uint16{0x5d5, 0xb60b, 0x9784},
			[]Link{{0, 1, 1, 1}, {0, 1, 13, 9}, {1, 2, 11, 14}},
			[]uint16{0x5d5, 0xb60b, 0x9784},
		},
	}
	for _, ex := range table {
		t.Run(ex.label, func(t *testing.T) {
			for _, limit := range []int{1, 2, 5} {
				c, err := Resolve(context.Background(), Book{ex.marks, ex.links}, limit, nil)
				if err != nil || !slices.Equal(c, ex.want) {
					t.Fatal(fmt.Sprintf("lanes=%d; initial %x; links %+v: got %x want %x (%v)", limit, ex.marks, ex.links, c, ex.want, err))
				}
			}
		})
	}
}
