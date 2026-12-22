package shelfweigh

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
			[]uint16{0xcdda, 0x134},
			[]Link{{0, 1, 15, 11}},
			[]uint16{0x48, 0x110},
		},
		{
			"fork-1",
			[]uint16{0x117c, 0x3daa, 0xfc45, 0x3dec},
			[]Link{{0, 1, 13, 3}, {0, 2, 4, 0}, {0, 3, 10, 2}},
			[]uint16{0xc, 0x480, 0xf400, 0xc80},
		},
		{
			"directed-cycle-2",
			[]uint16{0xb2f5, 0x5458, 0x996a, 0xc2cb},
			[]Link{{0, 1, 1, 9}, {1, 2, 14, 15}, {2, 0, 8, 1}, {2, 3, 8, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0xad19, 0x762f},
			[]Link{{1, 1, 1, 1}},
			[]uint16{0xad19, 0x762f},
		},
		{
			"chain-back-4",
			[]uint16{0x4d54, 0x3cfa, 0xadc1, 0x2cd7, 0x2afb},
			[]Link{{3, 4, 0, 8}, {2, 3, 10, 14}, {1, 2, 2, 0}, {0, 1, 4, 13}},
			[]uint16{0x4000, 0x20, 0x8000, 0x800, 0x2},
		},
		{
			"split-family-5",
			[]uint16{0xbf4, 0xf111, 0xa79b, 0x3c86, 0x1024, 0x97d3},
			[]Link{{0, 1, 3, 4}, {2, 3, 4, 2}, {3, 4, 10, 8}},
			[]uint16{0x20, 0x10, 0x0, 0x0, 0x0, 0x97d3},
		},
		{
			"two-labels-6",
			[]uint16{0x6fbb, 0x190b, 0xdd22},
			[]Link{{0, 1, 11, 4}, {0, 1, 11, 4}, {1, 2, 0, 8}},
			[]uint16{0x20, 0x1000, 0x2},
		},
		{
			"one-link-7",
			[]uint16{0x76c6, 0x32dc},
			[]Link{{0, 1, 5, 8}},
			[]uint16{0x4240, 0x250},
		},
		{
			"fork-8",
			[]uint16{0xaae1, 0xe7e7, 0xb2f6, 0x5726},
			[]Link{{0, 1, 0, 6}, {0, 2, 1, 10}, {0, 3, 0, 12}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xb2e4, 0x3005, 0x68be, 0x2e91},
			[]Link{{0, 1, 0, 0}, {1, 2, 12, 11}, {2, 0, 12, 13}, {2, 3, 5, 10}},
			[]uint16{0x1000, 0x1000, 0x2000, 0x80},
		},
		{
			"self-port-10",
			[]uint16{0x20f4, 0x0},
			[]Link{{1, 1, 2, 2}},
			[]uint16{0x20f4, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xd7ea, 0x66b7, 0x8062, 0xf75a, 0xc90a},
			[]Link{{3, 4, 5, 2}, {2, 3, 1, 0}, {1, 2, 2, 3}, {0, 1, 3, 9}},
			[]uint16{0x20, 0x4, 0x2, 0x2, 0x2},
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
