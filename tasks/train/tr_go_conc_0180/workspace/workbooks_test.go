package modesleeve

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
			[]uint16{0x24ed, 0x157c},
			[]Link{{0, 1, 3, 14}},
			[]uint16{0x5, 0x157c},
		},
		{
			"fork-1",
			[]uint16{0x97af, 0x8196, 0x731a, 0x3f25},
			[]Link{{0, 1, 12, 14}, {0, 2, 1, 5}, {0, 3, 4, 0}},
			[]uint16{0xf, 0x8194, 0x731a, 0x3f25},
		},
		{
			"directed-cycle-2",
			[]uint16{0x31a1, 0x1c6e, 0xe505, 0x2ebc},
			[]Link{{0, 1, 10, 0}, {1, 2, 7, 1}, {2, 0, 0, 12}, {2, 3, 8, 12}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x6dbd, 0xe1c5},
			[]Link{{1, 1, 2, 0}},
			[]uint16{0x6dbd, 0x5},
		},
		{
			"chain-back-4",
			[]uint16{0x5c8b, 0xe491, 0x38de, 0x3ef6, 0x590b},
			[]Link{{3, 4, 1, 12}, {2, 3, 13, 8}, {1, 2, 7, 12}, {0, 1, 13, 5}},
			[]uint16{0x1c8b, 0xe490, 0x1084, 0x24b2, 0x180a},
		},
		{
			"split-family-5",
			[]uint16{0xf5ea, 0x361b, 0xdaf4, 0x6002, 0xe2df, 0x4f2e},
			[]Link{{0, 1, 9, 9}, {2, 3, 8, 2}, {3, 4, 3, 13}},
			[]uint16{0x1ea, 0x2208, 0x0, 0x0, 0x0, 0x4f2e},
		},
		{
			"two-labels-6",
			[]uint16{0x7b11, 0x2f04, 0xfb17},
			[]Link{{0, 1, 11, 13}, {0, 1, 2, 12}, {1, 2, 9, 0}},
			[]uint16{0x311, 0x2f04, 0x9201},
		},
		{
			"one-link-7",
			[]uint16{0x894, 0x7300},
			[]Link{{0, 1, 9, 0}},
			[]uint16{0x894, 0x5200},
		},
		{
			"fork-8",
			[]uint16{0x6b24, 0xe33c, 0xf49a, 0x108d},
			[]Link{{0, 1, 9, 13}, {0, 2, 2, 6}, {0, 3, 1, 8}},
			[]uint16{0x24, 0x8208, 0x4000, 0x80},
		},
		{
			"directed-cycle-9",
			[]uint16{0x39be, 0x8781, 0x1f65, 0x665e},
			[]Link{{0, 1, 10, 2}, {1, 2, 0, 8}, {2, 0, 7, 6}, {2, 3, 10, 5}},
			[]uint16{0x1c, 0x8480, 0x1, 0x665e},
		},
		{
			"self-port-10",
			[]uint16{0x1a9b, 0x0},
			[]Link{{1, 1, 9, 8}},
			[]uint16{0x1a9b, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x4b47, 0x8ded, 0xf18c, 0x4535, 0x5a62},
			[]Link{{3, 4, 10, 8}, {2, 3, 1, 6}, {1, 2, 15, 12}, {0, 1, 12, 4}},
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
