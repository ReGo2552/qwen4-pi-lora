package cardaperture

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
			[]uint16{0xe6c9, 0xdb4d},
			[]Link{{0, 1, 2, 4}},
			[]uint16{0x66c9, 0xdb4c},
		},
		{
			"fork-1",
			[]uint16{0x4f00, 0xeb62, 0x8545, 0x4deb},
			[]Link{{0, 1, 4, 14}, {0, 2, 10, 2}, {0, 3, 10, 4}},
			[]uint16{0x4900, 0x8002, 0x144, 0x49e2},
		},
		{
			"directed-cycle-2",
			[]uint16{0x8c47, 0x7fb4, 0xbad8, 0xe520},
			[]Link{{0, 1, 5, 5}, {1, 2, 6, 2}, {2, 0, 9, 0}, {2, 3, 1, 15}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x1b24, 0xd5e1},
			[]Link{{1, 1, 7, 14}},
			[]uint16{0x1b24, 0xd5e1},
		},
		{
			"chain-back-4",
			[]uint16{0x138f, 0x1d57, 0x8f37, 0xcffe, 0xcd95},
			[]Link{{3, 4, 2, 14}, {2, 3, 2, 8}, {1, 2, 4, 7}, {0, 1, 2, 8}},
			[]uint16{0x138f, 0x117, 0x8d00, 0xc7ec, 0xcd95},
		},
		{
			"split-family-5",
			[]uint16{0xa312, 0x189d, 0x9b86, 0xd847, 0x64ce, 0xbde1},
			[]Link{{0, 1, 5, 12}, {2, 3, 3, 2}, {3, 4, 0, 6}},
			[]uint16{0xa100, 0x18, 0x8b84, 0x4046, 0x4046, 0xbde1},
		},
		{
			"two-labels-6",
			[]uint16{0xebf4, 0xe40e, 0xdc9e},
			[]Link{{0, 1, 3, 6}, {0, 1, 10, 6}, {1, 2, 2, 14}},
			[]uint16{0xebf4, 0xe40e, 0x9c9e},
		},
		{
			"one-link-7",
			[]uint16{0x223f, 0x9672},
			[]Link{{0, 1, 15, 10}},
			[]uint16{0x2237, 0x1672},
		},
		{
			"fork-8",
			[]uint16{0x29d9, 0xa03d, 0x4251, 0x27c3},
			[]Link{{0, 1, 10, 6}, {0, 2, 6, 6}, {0, 3, 5, 4}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x65dd, 0xe3fd, 0x98c, 0x87be},
			[]Link{{0, 1, 1, 2}, {1, 2, 1, 0}, {2, 0, 9, 4}, {2, 3, 2, 6}},
			[]uint16{0x64cd, 0x82dc, 0x98c, 0x86ae},
		},
		{
			"self-port-10",
			[]uint16{0xa973, 0x0},
			[]Link{{1, 1, 7, 2}},
			[]uint16{0xa973, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x10f1, 0x747e, 0x37a0, 0x80ad, 0x325a},
			[]Link{{3, 4, 9, 5}, {2, 3, 9, 0}, {1, 2, 10, 10}, {0, 1, 8, 6}},
			[]uint16{0xa1, 0x5a, 0x2580, 0x20, 0x2000},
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
