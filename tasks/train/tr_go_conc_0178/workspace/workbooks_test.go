package milelatch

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
			[]uint16{0xf2d9, 0x1cd9},
			[]Link{{0, 1, 6, 13}},
			[]uint16{0xc059, 0x1c80},
		},
		{
			"fork-1",
			[]uint16{0xf65a, 0x5614, 0xeb6d, 0xbadd},
			[]Link{{0, 1, 4, 13}, {0, 2, 15, 9}, {0, 3, 1, 4}},
			[]uint16{0xc000, 0x1600, 0x36d, 0x1c},
		},
		{
			"directed-cycle-2",
			[]uint16{0x8db1, 0x38f1, 0xf125, 0xf93c},
			[]Link{{0, 1, 12, 14}, {1, 2, 3, 3}, {2, 0, 5, 3}, {2, 3, 8, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x6792, 0xa5bc},
			[]Link{{1, 1, 13, 8}},
			[]uint16{0x6792, 0x0},
		},
		{
			"chain-back-4",
			[]uint16{0xdf0d, 0x961f, 0xe5b3, 0xf325, 0xf5c6},
			[]Link{{3, 4, 5, 11}, {2, 3, 0, 11}, {1, 2, 12, 1}, {0, 1, 13, 10}},
			[]uint16{0x1800, 0x61c, 0xe001, 0x24, 0x5c0},
		},
		{
			"split-family-5",
			[]uint16{0xf637, 0x8577, 0xb9d0, 0x2256, 0x316b, 0xb5f0},
			[]Link{{0, 1, 13, 8}, {2, 3, 7, 12}, {3, 4, 8, 13}},
			[]uint16{0x3600, 0x8177, 0x0, 0x0, 0x0, 0xb5f0},
		},
		{
			"two-labels-6",
			[]uint16{0xffbb, 0xa05, 0xfd84},
			[]Link{{0, 1, 7, 10}, {0, 1, 11, 9}, {1, 2, 10, 3}},
			[]uint16{0x800, 0x200, 0xf804},
		},
		{
			"one-link-7",
			[]uint16{0xe0af, 0xc6c8},
			[]Link{{0, 1, 13, 4}},
			[]uint16{0x20a0, 0xc008},
		},
		{
			"fork-8",
			[]uint16{0xc20d, 0x422a, 0xfdf1, 0x75be},
			[]Link{{0, 1, 0, 4}, {0, 2, 10, 3}, {0, 3, 15, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x3ad5, 0x1473, 0xce7a, 0xd469},
			[]Link{{0, 1, 11, 8}, {1, 2, 13, 3}, {2, 0, 6, 9}, {2, 3, 1, 6}},
			[]uint16{0x200, 0x1070, 0xc002, 0x68},
		},
		{
			"self-port-10",
			[]uint16{0xe9e2, 0x0},
			[]Link{{1, 1, 5, 1}},
			[]uint16{0xe9e2, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x319a, 0xfde9, 0xfe46, 0xa7c8, 0xb82b},
			[]Link{{3, 4, 7, 15}, {2, 3, 7, 6}, {1, 2, 11, 5}, {0, 1, 1, 12}},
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
