package reeddelays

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
			[]uint16{0x416b, 0x8511},
			[]Link{{0, 1, 11, 8}},
			[]uint16{0x16b, 0x8511},
		},
		{
			"fork-1",
			[]uint16{0x7886, 0x90e3, 0x3591, 0xd412},
			[]Link{{0, 1, 1, 7}, {0, 2, 8, 11}, {0, 3, 6, 15}},
			[]uint16{0x1086, 0x90e2, 0x3590, 0xd412},
		},
		{
			"directed-cycle-2",
			[]uint16{0xc0a, 0xc9e1, 0x81ba, 0x3500},
			[]Link{{0, 1, 5, 6}, {1, 2, 12, 1}, {2, 0, 14, 15}, {2, 3, 11, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x6ba4, 0xfccc},
			[]Link{{1, 1, 11, 2}},
			[]uint16{0x6ba4, 0xfccc},
		},
		{
			"chain-back-4",
			[]uint16{0x2ee8, 0x5e59, 0xa4b2, 0x314e, 0xef68},
			[]Link{{3, 4, 15, 10}, {2, 3, 15, 8}, {1, 2, 9, 12}, {0, 1, 6, 12}},
			[]uint16{0xee8, 0xe58, 0x24b0, 0x3140, 0xef40},
		},
		{
			"split-family-5",
			[]uint16{0x8bc5, 0x9a0a, 0xc6f3, 0x6b71, 0x1a8c, 0xaf7e},
			[]Link{{0, 1, 14, 15}, {2, 3, 5, 1}, {3, 4, 14, 11}},
			[]uint16{0x8bc5, 0x9a0a, 0x273, 0xb71, 0x1a8c, 0xaf7e},
		},
		{
			"two-labels-6",
			[]uint16{0x8506, 0x315f, 0x1952},
			[]Link{{0, 1, 6, 10}, {0, 1, 13, 0}, {1, 2, 15, 11}},
			[]uint16{0x106, 0x115e, 0x1952},
		},
		{
			"one-link-7",
			[]uint16{0xb7ef, 0x4e08},
			[]Link{{0, 1, 14, 4}},
			[]uint16{0x7ef, 0x4e08},
		},
		{
			"fork-8",
			[]uint16{0x3cbe, 0x1010, 0x261, 0xfd4},
			[]Link{{0, 1, 11, 2}, {0, 2, 8, 15}, {0, 3, 6, 4}},
			[]uint16{0x1e, 0x1010, 0x260, 0xfd4},
		},
		{
			"directed-cycle-9",
			[]uint16{0x57c6, 0x2347, 0xbde9, 0xb47f},
			[]Link{{0, 1, 2, 7}, {1, 2, 10, 8}, {2, 0, 10, 8}, {2, 3, 3, 5}},
			[]uint16{0x40, 0x40, 0x40, 0x2040},
		},
		{
			"self-port-10",
			[]uint16{0xea13, 0x0},
			[]Link{{1, 1, 9, 14}},
			[]uint16{0xea13, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xb11f, 0x10f8, 0xb360, 0x8f8c, 0xabc2},
			[]Link{{3, 4, 13, 14}, {2, 3, 13, 2}, {1, 2, 12, 2}, {0, 1, 8, 9}},
			[]uint16{0x1f, 0xf8, 0x8360, 0x8b80, 0xab80},
		},
		{
			"split-family-12",
			[]uint16{0x7cd8, 0x1e9c, 0x6dd5, 0x5f3f, 0x7797, 0xdf6c},
			[]Link{{0, 1, 3, 9}, {2, 3, 12, 6}, {3, 4, 11, 15}},
			[]uint16{0x1c98, 0x1e98, 0x4dd5, 0x5f3f, 0x7797, 0xdf6c},
		},
		{
			"two-labels-13",
			[]uint16{0x85fc, 0xb5fe, 0x1eae},
			[]Link{{0, 1, 11, 14}, {0, 1, 14, 11}, {1, 2, 5, 13}},
			[]uint16{0x5fc, 0x15fc, 0x1eac},
		},
		{
			"one-link-14",
			[]uint16{0x4045, 0x7328},
			[]Link{{0, 1, 9, 5}},
			[]uint16{0x4045, 0x7328},
		},
		{
			"fork-15",
			[]uint16{0xd3de, 0x19c9, 0x80c8, 0x1ef3},
			[]Link{{0, 1, 10, 8}, {0, 2, 8, 6}, {0, 3, 5, 12}},
			[]uint16{0xde, 0x19c8, 0x80c8, 0x1ef2},
		},
		{
			"directed-cycle-16",
			[]uint16{0xb335, 0xe866, 0xbdf2, 0x4ad3},
			[]Link{{0, 1, 14, 10}, {1, 2, 6, 12}, {2, 0, 13, 12}, {2, 3, 12, 10}},
			[]uint16{0x20, 0x20, 0x20, 0x4ac0},
		},
		{
			"self-port-17",
			[]uint16{0x6569, 0x9c34},
			[]Link{{1, 1, 0, 0}},
			[]uint16{0x6569, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0xe2ab, 0x511d, 0x1063, 0x6591, 0x2cd4},
			[]Link{{3, 4, 1, 3}, {2, 3, 6, 10}, {1, 2, 15, 3}, {0, 1, 11, 4}},
			[]uint16{0xb, 0x1d, 0x63, 0x91, 0xd4},
		},
		{
			"split-family-19",
			[]uint16{0xf8ad, 0x76ef, 0x3b98, 0x77de, 0xdfbb, 0x87b8},
			[]Link{{0, 1, 3, 1}, {2, 3, 14, 10}, {3, 4, 12, 14}},
			[]uint16{0xad, 0x6ef, 0x3b98, 0x77d8, 0xdfb8, 0x87b8},
		},
		{
			"two-labels-20",
			[]uint16{0xd2bb, 0xf01c, 0x93b5},
			[]Link{{0, 1, 6, 12}, {0, 1, 10, 2}, {1, 2, 10, 15}},
			[]uint16{0x90bb, 0xb01c, 0x93b4},
		},
		{
			"one-link-21",
			[]uint16{0x5dc8, 0x0},
			[]Link{{0, 1, 0, 12}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x510d, 0x6ddd, 0xc685, 0x5186},
			[]Link{{0, 1, 14, 12}, {0, 2, 12, 11}, {0, 3, 12, 10}},
			[]uint16{0x410d, 0x6ddd, 0xc685, 0x5186},
		},
		{
			"directed-cycle-23",
			[]uint16{0x9948, 0x1db8, 0xab3c, 0x7bf3},
			[]Link{{0, 1, 3, 10}, {1, 2, 13, 8}, {2, 0, 4, 1}, {2, 3, 2, 8}},
			[]uint16{0x908, 0xdb8, 0x928, 0x6bf0},
		},
		{
			"self-port-24",
			[]uint16{0x9d19, 0xc82f},
			[]Link{{1, 1, 7, 15}},
			[]uint16{0x9d19, 0xc82f},
		},
		{
			"chain-back-25",
			[]uint16{0xb599, 0x9369, 0xc72a, 0xc32d, 0x3f1a},
			[]Link{{3, 4, 14, 9}, {2, 3, 13, 12}, {1, 2, 10, 12}, {0, 1, 15, 14}},
			[]uint16{0x199, 0x369, 0x32a, 0x32c, 0x3f18},
		},
		{
			"split-family-26",
			[]uint16{0x466e, 0x2bba, 0x86ad, 0x5aa2, 0x84cd, 0xbe09},
			[]Link{{0, 1, 7, 5}, {2, 3, 13, 14}, {3, 4, 0, 12}},
			[]uint16{0x26e, 0x2bba, 0xad, 0x82, 0xcc, 0xbe09},
		},
		{
			"two-labels-27",
			[]uint16{0xd760, 0xdee3, 0x3053},
			[]Link{{0, 1, 15, 12}, {0, 1, 15, 14}, {1, 2, 15, 4}},
			[]uint16{0x1760, 0x1ae0, 0x3040},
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
