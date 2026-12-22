package stairflute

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
			[]uint16{0x5afa, 0x7cb5},
			[]Link{{0, 1, 10, 7}},
			[]uint16{0x5afa, 0x7cb4},
		},
		{
			"fork-1",
			[]uint16{0xb901, 0xb655, 0x4003, 0x595e},
			[]Link{{0, 1, 9, 12}, {0, 2, 14, 12}, {0, 3, 14, 9}},
			[]uint16{0x1101, 0xb654, 0x4002, 0x595e},
		},
		{
			"directed-cycle-2",
			[]uint16{0x38a2, 0xbb75, 0x318a, 0x137c},
			[]Link{{0, 1, 12, 3}, {1, 2, 12, 6}, {2, 0, 9, 3}, {2, 3, 8, 12}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x604d, 0x9693},
			[]Link{{1, 1, 14, 15}},
			[]uint16{0x604d, 0x0},
		},
		{
			"chain-back-4",
			[]uint16{0x146d, 0x21d0, 0x3149, 0x72c9, 0xaec4},
			[]Link{{3, 4, 15, 10}, {2, 3, 9, 8}, {1, 2, 7, 12}, {0, 1, 7, 8}},
			[]uint16{0x468, 0x110, 0x3040, 0x248, 0x2ec0},
		},
		{
			"split-family-5",
			[]uint16{0x13de, 0xc101, 0x3710, 0xb264, 0x7525, 0x7e7f},
			[]Link{{0, 1, 13, 9}, {2, 3, 15, 5}, {3, 4, 8, 13}},
			[]uint16{0x13dc, 0xc000, 0x3600, 0x64, 0x1520, 0x7e7f},
		},
		{
			"two-labels-6",
			[]uint16{0x5587, 0x8afe, 0x4dd5},
			[]Link{{0, 1, 6, 1}, {0, 1, 15, 13}, {1, 2, 3, 14}},
			[]uint16{0x5586, 0xae8, 0x554},
		},
		{
			"one-link-7",
			[]uint16{0x4c78, 0xf5bf},
			[]Link{{0, 1, 4, 8}},
			[]uint16{0x4c68, 0x113e},
		},
		{
			"fork-8",
			[]uint16{0x7bec, 0xc00d, 0x4cde, 0x120},
			[]Link{{0, 1, 14, 2}, {0, 2, 11, 9}, {0, 3, 2, 0}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x55ac, 0xf926, 0x22e5, 0x37d6},
			[]Link{{0, 1, 4, 13}, {1, 2, 7, 8}, {2, 0, 9, 0}, {2, 3, 9, 2}},
			[]uint16{0x4080, 0x6800, 0x60, 0x706},
		},
		{
			"self-port-10",
			[]uint16{0xbca0, 0x0},
			[]Link{{1, 1, 13, 9}},
			[]uint16{0xbca0, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x2780, 0xf3d6, 0xc7e4, 0x66a, 0xd09f},
			[]Link{{3, 4, 11, 14}, {2, 3, 8, 12}, {1, 2, 5, 2}, {0, 1, 15, 6}},
			[]uint16{0x100, 0x1200, 0x4, 0x448, 0x1012},
		},
		{
			"split-family-12",
			[]uint16{0xc245, 0xfa80, 0x5cf8, 0xbfb3, 0x8790, 0x198f},
			[]Link{{0, 1, 14, 13}, {2, 3, 11, 9}, {3, 4, 3, 8}},
			[]uint16{0x4244, 0x7a80, 0x1078, 0x20a0, 0x700, 0x198f},
		},
		{
			"two-labels-13",
			[]uint16{0xd51b, 0x40ee, 0x3a4d},
			[]Link{{0, 1, 11, 4}, {0, 1, 2, 13}, {1, 2, 14, 10}},
			[]uint16{0x551a, 0x40ee, 0x3a4c},
		},
		{
			"one-link-14",
			[]uint16{0xce39, 0x91a0},
			[]Link{{0, 1, 3, 5}},
			[]uint16{0x4c28, 0x1120},
		},
		{
			"fork-15",
			[]uint16{0x7c8e, 0xfa5, 0xdf8f, 0x2e3},
			[]Link{{0, 1, 6, 11}, {0, 2, 14, 2}, {0, 3, 3, 5}},
			[]uint16{0x7c80, 0x624, 0x160e, 0x262},
		},
		{
			"directed-cycle-16",
			[]uint16{0xe1fb, 0x66b6, 0x97ae, 0x68da},
			[]Link{{0, 1, 4, 2}, {1, 2, 15, 9}, {2, 0, 4, 7}, {2, 3, 14, 15}},
			[]uint16{0x68, 0x16, 0x1628, 0x6880},
		},
		{
			"self-port-17",
			[]uint16{0xdd14, 0xdacd},
			[]Link{{1, 1, 4, 8}},
			[]uint16{0xdd14, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x102d, 0xd11f, 0x52dc, 0xb74a, 0x17e8},
			[]Link{{3, 4, 6, 1}, {2, 3, 11, 11}, {1, 2, 6, 13}, {0, 1, 0, 3}},
			[]uint16{0x1005, 0x411e, 0x52c8, 0x174a, 0x17e8},
		},
		{
			"split-family-19",
			[]uint16{0x8dd2, 0x64e8, 0xb515, 0xcdbc, 0x2ae0, 0x8fd9},
			[]Link{{0, 1, 11, 5}, {2, 3, 7, 9}, {3, 4, 12, 13}},
			[]uint16{0xc80, 0x460, 0x1515, 0x4ca8, 0x2ae0, 0x8fd9},
		},
		{
			"two-labels-20",
			[]uint16{0x6600, 0x3e5a, 0x71fd},
			[]Link{{0, 1, 9, 8}, {0, 1, 12, 1}, {1, 2, 12, 12}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x7535, 0x0},
			[]Link{{0, 1, 2, 10}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x769f, 0x9395, 0x1875, 0xae26},
			[]Link{{0, 1, 14, 15}, {0, 2, 0, 11}, {0, 3, 12, 4}},
			[]uint16{0x7688, 0x8080, 0x1074, 0x2e20},
		},
		{
			"directed-cycle-23",
			[]uint16{0xa584, 0xecc8, 0x3ee0, 0x1453},
			[]Link{{0, 1, 12, 6}, {1, 2, 0, 9}, {2, 0, 0, 5}, {2, 3, 8, 2}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x33cc, 0x4fc2},
			[]Link{{1, 1, 14, 1}},
			[]uint16{0x33cc, 0x0},
		},
		{
			"chain-back-25",
			[]uint16{0xbe44, 0xa0dc, 0x1af8, 0x8d73, 0x9afe},
			[]Link{{3, 4, 9, 6}, {2, 3, 0, 4}, {1, 2, 6, 13}, {0, 1, 1, 13}},
			[]uint16{0x1e44, 0x2058, 0x12e8, 0xc60, 0x8880},
		},
		{
			"split-family-26",
			[]uint16{0x561f, 0x114, 0x6d8, 0x9749, 0xecf4, 0x8f2e},
			[]Link{{0, 1, 5, 2}, {2, 3, 5, 2}, {3, 4, 8, 7}},
			[]uint16{0x1608, 0x114, 0x2c8, 0x1740, 0x474, 0x8f2e},
		},
		{
			"two-labels-27",
			[]uint16{0x463c, 0xf9c, 0x2ac6},
			[]Link{{0, 1, 5, 13}, {0, 1, 9, 4}, {1, 2, 14, 7}},
			[]uint16{0x463c, 0xf9c, 0x2ac6},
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
