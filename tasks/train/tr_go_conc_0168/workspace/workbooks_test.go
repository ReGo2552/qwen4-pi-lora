package hollowcup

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
			[]uint16{0xbedd, 0x1d69},
			[]Link{{0, 1, 5, 7}},
			[]uint16{0x11, 0xc40},
		},
		{
			"fork-1",
			[]uint16{0x8850, 0x30a7, 0x32a2, 0xdd09},
			[]Link{{0, 1, 3, 13}, {0, 2, 11, 11}, {0, 3, 10, 5}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-2",
			[]uint16{0x6050, 0xddd2, 0xf91b, 0x8dd3},
			[]Link{{0, 1, 6, 10}, {1, 2, 6, 4}, {2, 0, 13, 14}, {2, 3, 0, 13}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x5109, 0x4834},
			[]Link{{1, 1, 12, 6}},
			[]uint16{0x5109, 0x4834},
		},
		{
			"chain-back-4",
			[]uint16{0xabda, 0x69d0, 0x1399, 0x89d0, 0x64d},
			[]Link{{3, 4, 13, 14}, {2, 3, 1, 15}, {1, 2, 4, 12}, {0, 1, 11, 3}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-5",
			[]uint16{0xdff, 0x2295, 0x2cb2, 0xcc53, 0x8e07, 0xfade},
			[]Link{{0, 1, 15, 7}, {2, 3, 2, 6}, {3, 4, 1, 9}},
			[]uint16{0x13f, 0x2290, 0x10, 0x4440, 0x8800, 0xfade},
		},
		{
			"two-labels-6",
			[]uint16{0x5bb2, 0x9657, 0x275d},
			[]Link{{0, 1, 3, 15}, {0, 1, 6, 4}, {1, 2, 1, 12}},
			[]uint16{0x132, 0x1200, 0x2400},
		},
		{
			"one-link-7",
			[]uint16{0x4cff, 0xc5c4},
			[]Link{{0, 1, 1, 8}},
			[]uint16{0x77, 0xc400},
		},
		{
			"fork-8",
			[]uint16{0x3c40, 0xc558, 0x6407, 0x1506},
			[]Link{{0, 1, 15, 8}, {0, 2, 11, 10}, {0, 3, 0, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x14cb, 0x3bfa, 0x2091, 0x43c6},
			[]Link{{0, 1, 14, 5}, {1, 2, 0, 9}, {2, 0, 4, 7}, {2, 3, 5, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0x14bb, 0x0},
			[]Link{{1, 1, 15, 9}},
			[]uint16{0x14bb, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xa680, 0x1d40, 0x6107, 0x9fa9, 0x77c0},
			[]Link{{3, 4, 10, 2}, {2, 3, 8, 1}, {1, 2, 1, 10}, {0, 1, 6, 3}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x84da, 0xdd34, 0x69e6, 0x52fc, 0xd5d4, 0xf525},
			[]Link{{0, 1, 12, 2}, {2, 3, 7, 6}, {3, 4, 2, 7}},
			[]uint16{0xda, 0xdc00, 0x100, 0x200, 0x8000, 0xf525},
		},
		{
			"two-labels-13",
			[]uint16{0xc398, 0xbdc9, 0x87f8},
			[]Link{{0, 1, 13, 7}, {0, 1, 0, 15}, {1, 2, 11, 13}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-14",
			[]uint16{0xc402, 0x36a6},
			[]Link{{0, 1, 15, 8}},
			[]uint16{0x2, 0x2600},
		},
		{
			"fork-15",
			[]uint16{0x4cfc, 0x14a1, 0x55d8, 0x4abd},
			[]Link{{0, 1, 7, 9}, {0, 2, 13, 4}, {0, 3, 10, 8}},
			[]uint16{0x34, 0x4a0, 0x4480, 0x4800},
		},
		{
			"directed-cycle-16",
			[]uint16{0x6d88, 0x6523, 0x2e53, 0xe05c},
			[]Link{{0, 1, 14, 7}, {1, 2, 6, 0}, {2, 0, 12, 12}, {2, 3, 3, 3}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-17",
			[]uint16{0x1de3, 0xdeb6},
			[]Link{{1, 1, 3, 15}},
			[]uint16{0x1de3, 0xdeb6},
		},
		{
			"chain-back-18",
			[]uint16{0xef45, 0x9dc1, 0x215c, 0x7655, 0xb956},
			[]Link{{3, 4, 7, 10}, {2, 3, 1, 7}, {1, 2, 0, 1}, {0, 1, 13, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-19",
			[]uint16{0xf467, 0xa566, 0xe32d, 0xce5, 0xc052, 0x19d6},
			[]Link{{0, 1, 3, 10}, {2, 3, 11, 7}, {3, 4, 12, 1}},
			[]uint16{0x467, 0xa560, 0x21, 0xcc0, 0xc000, 0x19d6},
		},
		{
			"two-labels-20",
			[]uint16{0x56f5, 0xc959, 0x5729},
			[]Link{{0, 1, 6, 4}, {0, 1, 10, 5}, {1, 2, 7, 10}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x45f8, 0x0},
			[]Link{{0, 1, 3, 13}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x1b31, 0x7e87, 0x8667, 0x9e04},
			[]Link{{0, 1, 2, 9}, {0, 2, 12, 1}, {0, 3, 0, 3}},
			[]uint16{0x331, 0x4c84, 0x8660, 0x9e04},
		},
		{
			"directed-cycle-23",
			[]uint16{0xf425, 0xa279, 0x9ddb, 0xd6e1},
			[]Link{{0, 1, 5, 2}, {1, 2, 7, 2}, {2, 0, 13, 7}, {2, 3, 3, 4}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x4ce7, 0x40ef},
			[]Link{{1, 1, 0, 12}},
			[]uint16{0x4ce7, 0x40ef},
		},
		{
			"chain-back-25",
			[]uint16{0x1035, 0x7821, 0xe6ba, 0x9afa, 0x4daf},
			[]Link{{3, 4, 15, 0}, {2, 3, 12, 5}, {1, 2, 5, 0}, {0, 1, 10, 15}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-26",
			[]uint16{0x7cf8, 0xe43a, 0x1309, 0x9f31, 0xd49f, 0xccd0},
			[]Link{{0, 1, 0, 9}, {2, 3, 15, 11}, {3, 4, 13, 4}},
			[]uint16{0x7cf8, 0xe438, 0x1, 0x700, 0xc000, 0xccd0},
		},
		{
			"two-labels-27",
			[]uint16{0xb01, 0x5df0, 0x767a},
			[]Link{{0, 1, 7, 1}, {0, 1, 4, 7}, {1, 2, 10, 9}},
			[]uint16{0x1, 0x20, 0x4440},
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
