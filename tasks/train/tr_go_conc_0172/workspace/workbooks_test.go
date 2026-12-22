package cogscript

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
			[]uint16{0x5a7f, 0x338a},
			[]Link{{0, 1, 14, 6}},
			[]uint16{0x5a7f, 0x338a},
		},
		{
			"fork-1",
			[]uint16{0x5a2f, 0xfd9e, 0x4c85, 0xecf7},
			[]Link{{0, 1, 8, 6}, {0, 2, 12, 3}, {0, 3, 12, 10}},
			[]uint16{0x5a2f, 0xfd9e, 0x4c85, 0xecf7},
		},
		{
			"directed-cycle-2",
			[]uint16{0xd7bc, 0xcac, 0x70ca, 0xe3e5},
			[]Link{{0, 1, 4, 7}, {1, 2, 14, 8}, {2, 0, 11, 10}, {2, 3, 3, 7}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0xc8db, 0xe9bf},
			[]Link{{1, 1, 12, 13}},
			[]uint16{0xc8db, 0xe9bf},
		},
		{
			"chain-back-4",
			[]uint16{0x6d01, 0x963b, 0x7381, 0xb234, 0x7a8d},
			[]Link{{3, 4, 12, 8}, {2, 3, 10, 3}, {1, 2, 11, 14}, {0, 1, 11, 11}},
			[]uint16{0x6d01, 0x963b, 0x7381, 0xb234, 0x7a8d},
		},
		{
			"split-family-5",
			[]uint16{0x9f38, 0xef28, 0x6a2e, 0x3df, 0x6b3b, 0x5566},
			[]Link{{0, 1, 9, 8}, {2, 3, 7, 14}, {3, 4, 9, 6}},
			[]uint16{0x9f38, 0xef28, 0x6a2e, 0x3df, 0x6b3b, 0x5566},
		},
		{
			"two-labels-6",
			[]uint16{0x2f8c, 0x40bb, 0xb408},
			[]Link{{0, 1, 6, 10}, {0, 1, 6, 15}, {1, 2, 5, 8}},
			[]uint16{0x2f8c, 0x40bb, 0xb408},
		},
		{
			"one-link-7",
			[]uint16{0x5d07, 0x1be7},
			[]Link{{0, 1, 0, 4}},
			[]uint16{0x5d07, 0x1ae7},
		},
		{
			"fork-8",
			[]uint16{0x139, 0xa8f1, 0x33a4, 0xa630},
			[]Link{{0, 1, 10, 5}, {0, 2, 14, 7}, {0, 3, 3, 9}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x3c6c, 0x2696, 0x2e2a, 0xd5a4},
			[]Link{{0, 1, 1, 10}, {1, 2, 13, 10}, {2, 0, 6, 13}, {2, 3, 4, 7}},
			[]uint16{0x3c6c, 0x2696, 0x2e2a, 0xd5a4},
		},
		{
			"self-port-10",
			[]uint16{0xa436, 0x0},
			[]Link{{1, 1, 1, 8}},
			[]uint16{0xa436, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x5e77, 0xfaeb, 0xfb7e, 0x85ce, 0x99bb},
			[]Link{{3, 4, 2, 8}, {2, 3, 8, 7}, {1, 2, 12, 4}, {0, 1, 2, 3}},
			[]uint16{0x5e77, 0xfaeb, 0xfb7e, 0x85ce, 0x99bb},
		},
		{
			"split-family-12",
			[]uint16{0x5077, 0xb3f5, 0x53a6, 0x2bb5, 0x284e, 0xc933},
			[]Link{{0, 1, 14, 14}, {2, 3, 14, 0}, {3, 4, 4, 6}},
			[]uint16{0x5077, 0xb3f5, 0x1182, 0x2304, 0x284e, 0xc933},
		},
		{
			"two-labels-13",
			[]uint16{0x49f3, 0xf20b, 0xf186},
			[]Link{{0, 1, 9, 11}, {0, 1, 11, 15}, {1, 2, 2, 11}},
			[]uint16{0x49f3, 0xf20b, 0xf186},
		},
		{
			"one-link-14",
			[]uint16{0x33fa, 0x54df},
			[]Link{{0, 1, 14, 8}},
			[]uint16{0x33fa, 0x54df},
		},
		{
			"fork-15",
			[]uint16{0xaa9e, 0xabde, 0x63c1, 0x6f7b},
			[]Link{{0, 1, 4, 10}, {0, 2, 2, 15}, {0, 3, 12, 11}},
			[]uint16{0xaa9e, 0xabde, 0x63c1, 0x6b7b},
		},
		{
			"directed-cycle-16",
			[]uint16{0x2b6c, 0x29ba, 0x997c, 0x3951},
			[]Link{{0, 1, 2, 4}, {1, 2, 4, 5}, {2, 0, 8, 9}, {2, 3, 9, 11}},
			[]uint16{0x2b64, 0x9ba, 0x997c, 0x3951},
		},
		{
			"self-port-17",
			[]uint16{0x2a3b, 0x86e0},
			[]Link{{1, 1, 10, 14}},
			[]uint16{0x2a3b, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0xb4be, 0xf7da, 0xfdb4, 0x1913, 0x4f00},
			[]Link{{3, 4, 12, 10}, {2, 3, 1, 9}, {1, 2, 2, 11}, {0, 1, 5, 8}},
			[]uint16{0xb4be, 0xf7da, 0xfdb4, 0x1913, 0x4f00},
		},
		{
			"split-family-19",
			[]uint16{0xc5ae, 0xa767, 0x45be, 0xb901, 0xfeec, 0x6151},
			[]Link{{0, 1, 1, 10}, {2, 3, 5, 7}, {3, 4, 4, 5}},
			[]uint16{0xc5ae, 0xa767, 0x45be, 0xb901, 0xfeec, 0x6151},
		},
		{
			"two-labels-20",
			[]uint16{0x550a, 0x9312, 0x3bb4},
			[]Link{{0, 1, 9, 1}, {0, 1, 12, 1}, {1, 2, 7, 14}},
			[]uint16{0x4008, 0x210, 0x3bb4},
		},
		{
			"one-link-21",
			[]uint16{0xc73c, 0x0},
			[]Link{{0, 1, 9, 15}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x9390, 0x1b2b, 0x95ea, 0xec8},
			[]Link{{0, 1, 0, 5}, {0, 2, 3, 3}, {0, 3, 15, 8}},
			[]uint16{0x9390, 0x1b2b, 0x91aa, 0xec8},
		},
		{
			"directed-cycle-23",
			[]uint16{0x384, 0xb37e, 0x8715, 0x298b},
			[]Link{{0, 1, 0, 11}, {1, 2, 7, 8}, {2, 0, 12, 14}, {2, 3, 12, 13}},
			[]uint16{0x300, 0x803e, 0x300, 0x108},
		},
		{
			"self-port-24",
			[]uint16{0x8b1c, 0x3401},
			[]Link{{1, 1, 5, 14}},
			[]uint16{0x8b1c, 0x3401},
		},
		{
			"chain-back-25",
			[]uint16{0xf265, 0x34cc, 0x4b07, 0x874f, 0x6b73},
			[]Link{{3, 4, 14, 5}, {2, 3, 11, 6}, {1, 2, 13, 9}, {0, 1, 11, 11}},
			[]uint16{0xf265, 0x34cc, 0x4b07, 0x874f, 0x6b73},
		},
		{
			"split-family-26",
			[]uint16{0xa3ad, 0x4cf3, 0x9095, 0xf6ca, 0xce42, 0xe7ab},
			[]Link{{0, 1, 0, 6}, {2, 3, 5, 10}, {3, 4, 0, 7}},
			[]uint16{0xa3ad, 0x4cf3, 0x9095, 0xf6ca, 0xce42, 0xe7ab},
		},
		{
			"two-labels-27",
			[]uint16{0xaf4f, 0x83db, 0x47cb},
			[]Link{{0, 1, 5, 12}, {0, 1, 15, 14}, {1, 2, 7, 14}},
			[]uint16{0x834b, 0x834b, 0x47cb},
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
