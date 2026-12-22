package facetstrip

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
			[]uint16{0x71aa, 0x3c52},
			[]Link{{0, 1, 10, 0}},
			[]uint16{0x122, 0x2440},
		},
		{
			"fork-1",
			[]uint16{0x9845, 0xdf18, 0x1303, 0x7fa4},
			[]Link{{0, 1, 5, 9}, {0, 2, 5, 15}, {0, 3, 14, 14}},
			[]uint16{0x1, 0x1110, 0x1100, 0x420},
		},
		{
			"directed-cycle-2",
			[]uint16{0xf4a0, 0xc24c, 0x59b4, 0x9a74},
			[]Link{{0, 1, 15, 3}, {1, 2, 1, 1}, {2, 0, 11, 7}, {2, 3, 1, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x5d5a, 0xbb99},
			[]Link{{1, 1, 8, 10}},
			[]uint16{0x5d5a, 0x0},
		},
		{
			"chain-back-4",
			[]uint16{0x8d87, 0x767c, 0x51c9, 0xd2fd, 0xea79},
			[]Link{{3, 4, 4, 6}, {2, 3, 10, 6}, {1, 2, 9, 10}, {0, 1, 12, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-5",
			[]uint16{0xaea, 0x1d49, 0x20e9, 0xfed6, 0x9ffa, 0x951d},
			[]Link{{0, 1, 1, 1}, {2, 3, 14, 1}, {3, 4, 5, 8}},
			[]uint16{0xc8, 0xc00, 0x40, 0x800, 0x8000, 0x951d},
		},
		{
			"two-labels-6",
			[]uint16{0xf1cf, 0xb324, 0x9122},
			[]Link{{0, 1, 8, 6}, {0, 1, 12, 1}, {1, 2, 7, 3}},
			[]uint16{0x103, 0x204, 0x1120},
		},
		{
			"one-link-7",
			[]uint16{0x9102, 0x9972},
			[]Link{{0, 1, 11, 1}},
			[]uint16{0x2, 0x10},
		},
		{
			"fork-8",
			[]uint16{0xb0b2, 0x41ad, 0xd20c, 0xbf10},
			[]Link{{0, 1, 13, 9}, {0, 2, 5, 9}, {0, 3, 0, 9}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xc82f, 0xe532, 0x88e, 0x4050},
			[]Link{{0, 1, 4, 13}, {1, 2, 8, 3}, {2, 0, 7, 7}, {2, 3, 5, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0x4cd, 0x0},
			[]Link{{1, 1, 13, 14}},
			[]uint16{0x4cd, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x5083, 0x6d5e, 0xd8e2, 0x7e4f, 0x74a4},
			[]Link{{3, 4, 8, 10}, {2, 3, 11, 9}, {1, 2, 10, 6}, {0, 1, 0, 1}},
			[]uint16{0x3, 0x6, 0xc0, 0x3200, 0x6400},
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
