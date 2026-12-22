package calmrotor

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
			[]uint16{0xf7c5, 0x3780},
			[]Link{{0, 1, 7, 2}},
			[]uint16{0xf7c5, 0x3600},
		},
		{
			"fork-1",
			[]uint16{0xb5aa, 0xf916, 0xcefd, 0x674b},
			[]Link{{0, 1, 2, 6}, {0, 2, 3, 13}, {0, 3, 3, 12}},
			[]uint16{0xb5aa, 0xf800, 0x614, 0x101},
		},
		{
			"directed-cycle-2",
			[]uint16{0xd0d8, 0x8d7c, 0xb1fe, 0xcc9b},
			[]Link{{0, 1, 12, 2}, {1, 2, 3, 7}, {2, 0, 9, 5}, {2, 3, 13, 2}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x3270, 0xacf2},
			[]Link{{1, 1, 4, 0}},
			[]uint16{0x3270, 0xacf2},
		},
		{
			"chain-back-4",
			[]uint16{0xcf67, 0x6d8e, 0x5929, 0xb6cb, 0x5859},
			[]Link{{3, 4, 14, 12}, {2, 3, 6, 12}, {1, 2, 11, 8}, {0, 1, 7, 9}},
			[]uint16{0xcf67, 0x506, 0x101, 0x1, 0x1},
		},
		{
			"split-family-5",
			[]uint16{0xd79, 0x6976, 0x24e3, 0x69ae, 0x9853, 0xb0bd},
			[]Link{{0, 1, 9, 10}, {2, 3, 14, 9}, {3, 4, 10, 0}},
			[]uint16{0x511, 0x6860, 0x20a3, 0x2122, 0x11, 0xb0bd},
		},
		{
			"two-labels-6",
			[]uint16{0x53b2, 0x53f5, 0x9477},
			[]Link{{0, 1, 2, 15}, {0, 1, 8, 11}, {1, 2, 1, 2}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-7",
			[]uint16{0x7b47, 0xa933},
			[]Link{{0, 1, 2, 13}},
			[]uint16{0x3b03, 0x2132},
		},
		{
			"fork-8",
			[]uint16{0x338e, 0x47e4, 0xc731, 0xde43},
			[]Link{{0, 1, 0, 7}, {0, 2, 13, 11}, {0, 3, 14, 4}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xd5f0, 0x9baf, 0x87eb, 0x8f68},
			[]Link{{0, 1, 11, 8}, {1, 2, 10, 2}, {2, 0, 6, 2}, {2, 3, 1, 12}},
			[]uint16{0xc080, 0x101, 0x28, 0x440},
		},
		{
			"self-port-10",
			[]uint16{0xaedc, 0x0},
			[]Link{{1, 1, 7, 9}},
			[]uint16{0xaedc, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xdb0d, 0x498c, 0xcd2a, 0xc8b2, 0xc79},
			[]Link{{3, 4, 10, 5}, {2, 3, 6, 14}, {1, 2, 3, 5}, {0, 1, 10, 11}},
			[]uint16{0x1101, 0x4880, 0x502, 0x4020, 0x460},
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
