package reedstamp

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
			[]uint16{0x79b, 0xe39},
			[]Link{{0, 1, 12, 1}},
			[]uint16{0x180, 0x808},
		},
		{
			"fork-1",
			[]uint16{0xa2d0, 0x513c, 0xa095, 0xa69b},
			[]Link{{0, 1, 10, 7}, {0, 2, 10, 12}, {0, 3, 10, 8}},
			[]uint16{0x8010, 0x1008, 0x2001, 0x2001},
		},
		{
			"directed-cycle-2",
			[]uint16{0x798f, 0x4eb3, 0x43a8, 0xde89},
			[]Link{{0, 1, 5, 14}, {1, 2, 7, 13}, {2, 0, 0, 1}, {2, 3, 9, 12}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x74ff, 0xbd22},
			[]Link{{1, 1, 8, 10}},
			[]uint16{0x74ff, 0x100},
		},
		{
			"chain-back-4",
			[]uint16{0x6848, 0x5e7e, 0x19f8, 0x60ec, 0x40e6},
			[]Link{{3, 4, 1, 12}, {2, 3, 13, 7}, {1, 2, 2, 7}, {0, 1, 4, 7}},
			[]uint16{0x6808, 0x4012, 0x1000, 0x4, 0x4000},
		},
		{
			"split-family-5",
			[]uint16{0x8deb, 0xdf51, 0x5d6f, 0x54a9, 0x8299, 0xc90d},
			[]Link{{0, 1, 1, 6}, {2, 3, 4, 8}, {3, 4, 2, 9}},
			[]uint16{0x8da3, 0x5850, 0x505, 0x401, 0x200, 0xc90d},
		},
		{
			"two-labels-6",
			[]uint16{0xeecd, 0x7623, 0x21c3},
			[]Link{{0, 1, 9, 1}, {0, 1, 13, 13}, {1, 2, 8, 2}},
			[]uint16{0x8000, 0x2000, 0x1},
		},
		{
			"one-link-7",
			[]uint16{0x9fff, 0x7463},
			[]Link{{0, 1, 7, 13}},
			[]uint16{0x8661, 0x2420},
		},
		{
			"fork-8",
			[]uint16{0x4c19, 0x316a, 0x147b, 0x13f6},
			[]Link{{0, 1, 12, 14}, {0, 2, 7, 0}, {0, 3, 8, 13}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x1449, 0x472b, 0x1fe, 0x33ee},
			[]Link{{0, 1, 15, 1}, {1, 2, 11, 4}, {2, 0, 1, 6}, {2, 3, 2, 0}},
			[]uint16{0x8, 0x100, 0x40, 0x20},
		},
		{
			"self-port-10",
			[]uint16{0x61df, 0x0},
			[]Link{{1, 1, 9, 14}},
			[]uint16{0x61df, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x2a85, 0x5de0, 0xe12b, 0x56dd, 0x3dcf},
			[]Link{{3, 4, 15, 14}, {2, 3, 12, 2}, {1, 2, 7, 11}, {0, 1, 13, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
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
