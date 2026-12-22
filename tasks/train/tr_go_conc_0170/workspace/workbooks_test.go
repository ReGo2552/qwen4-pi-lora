package laddertabs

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
			[]uint16{0xcd94, 0x5c52},
			[]Link{{0, 1, 2, 15}},
			[]uint16{0x8594, 0x4c42},
		},
		{
			"fork-1",
			[]uint16{0x3e0b, 0x5370, 0x43f5, 0x949c},
			[]Link{{0, 1, 12, 1}, {0, 2, 6, 13}, {0, 3, 13, 2}},
			[]uint16{0x3e0b, 0x5370, 0x43f5, 0x949c},
		},
		{
			"directed-cycle-2",
			[]uint16{0x7fb4, 0x1eb1, 0x8484, 0x59a5},
			[]Link{{0, 1, 10, 5}, {1, 2, 14, 5}, {2, 0, 5, 10}, {2, 3, 0, 14}},
			[]uint16{0x4030, 0x1410, 0x480, 0x59a5},
		},
		{
			"self-port-3",
			[]uint16{0x8aeb, 0x3b8},
			[]Link{{1, 1, 7, 11}},
			[]uint16{0x8aeb, 0x208},
		},
		{
			"chain-back-4",
			[]uint16{0x9463, 0xd82, 0x3d3e, 0x8fed, 0xc12d},
			[]Link{{3, 4, 7, 7}, {2, 3, 12, 1}, {1, 2, 0, 5}, {0, 1, 0, 11}},
			[]uint16{0x9463, 0xd82, 0x3d3e, 0x8fed, 0xc12d},
		},
		{
			"split-family-5",
			[]uint16{0x5608, 0xb3b3, 0x68f, 0x2f2b, 0x867c, 0x5070},
			[]Link{{0, 1, 7, 5}, {2, 3, 9, 3}, {3, 4, 1, 0}},
			[]uint16{0x5608, 0xb3b3, 0x68f, 0x2f2b, 0x867c, 0x5070},
		},
		{
			"two-labels-6",
			[]uint16{0xf5af, 0xef1c, 0xb3a},
			[]Link{{0, 1, 13, 5}, {0, 1, 1, 3}, {1, 2, 12, 2}},
			[]uint16{0xf5af, 0xef1c, 0xb3a},
		},
		{
			"one-link-7",
			[]uint16{0x422e, 0x9452},
			[]Link{{0, 1, 4, 0}},
			[]uint16{0x422e, 0x9450},
		},
		{
			"fork-8",
			[]uint16{0x9a6b, 0x3c44, 0x7d9, 0x5c23},
			[]Link{{0, 1, 10, 13}, {0, 2, 11, 2}, {0, 3, 12, 1}},
			[]uint16{0x1a2b, 0x3c04, 0x7c9, 0x5c23},
		},
		{
			"directed-cycle-9",
			[]uint16{0xbd6f, 0x5964, 0xe89f, 0xe8bc},
			[]Link{{0, 1, 13, 12}, {1, 2, 4, 7}, {2, 0, 12, 7}, {2, 3, 0, 15}},
			[]uint16{0xbd6f, 0x5964, 0xe89f, 0xe8bc},
		},
		{
			"self-port-10",
			[]uint16{0x3e79, 0x0},
			[]Link{{1, 1, 6, 5}},
			[]uint16{0x3e79, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x5a00, 0xf7f, 0x4147, 0xc043, 0x20af},
			[]Link{{3, 4, 10, 12}, {2, 3, 0, 8}, {1, 2, 12, 15}, {0, 1, 4, 10}},
			[]uint16{0x5200, 0xf7f, 0x4147, 0x8003, 0x20af},
		},
		{
			"split-family-12",
			[]uint16{0x53a2, 0x855f, 0x3a57, 0x3eea, 0x3eb4, 0x24a2},
			[]Link{{0, 1, 3, 8}, {2, 3, 4, 9}, {3, 4, 11, 13}},
			[]uint16{0x53a2, 0x855f, 0x3a57, 0x3e6a, 0x3eb4, 0x24a2},
		},
		{
			"two-labels-13",
			[]uint16{0x9095, 0x162b, 0x2b15},
			[]Link{{0, 1, 12, 14}, {0, 1, 15, 10}, {1, 2, 2, 5}},
			[]uint16{0x9095, 0x62a, 0x2b10},
		},
		{
			"one-link-14",
			[]uint16{0x460, 0x7653},
			[]Link{{0, 1, 3, 2}},
			[]uint16{0x460, 0x7653},
		},
		{
			"fork-15",
			[]uint16{0x38b3, 0x2bd1, 0xf288, 0x61c2},
			[]Link{{0, 1, 9, 3}, {0, 2, 0, 14}, {0, 3, 0, 11}},
			[]uint16{0x38b3, 0x2bd1, 0xf288, 0x61c2},
		},
		{
			"directed-cycle-16",
			[]uint16{0xb8ab, 0x337f, 0x8a16, 0xee8a},
			[]Link{{0, 1, 6, 10}, {1, 2, 1, 4}, {2, 0, 9, 8}, {2, 3, 6, 15}},
			[]uint16{0xb8ab, 0x337f, 0x8a16, 0xee8a},
		},
		{
			"self-port-17",
			[]uint16{0x185, 0xee23},
			[]Link{{1, 1, 11, 0}},
			[]uint16{0x185, 0x8001},
		},
		{
			"chain-back-18",
			[]uint16{0xf760, 0x73dc, 0xc094, 0xcd7c, 0xcd8d},
			[]Link{{3, 4, 14, 9}, {2, 3, 15, 15}, {1, 2, 12, 5}, {0, 1, 3, 1}},
			[]uint16{0xf760, 0x73dc, 0xc094, 0xcd5c, 0xcd8d},
		},
		{
			"split-family-19",
			[]uint16{0xf116, 0xe6b8, 0x24c3, 0x3af3, 0x9342, 0x8f6b},
			[]Link{{0, 1, 13, 6}, {2, 3, 6, 10}, {3, 4, 2, 3}},
			[]uint16{0xf116, 0xe6b8, 0x24c3, 0x1a93, 0x9342, 0x8f6b},
		},
		{
			"two-labels-20",
			[]uint16{0x4a9f, 0xc959, 0x6814},
			[]Link{{0, 1, 13, 2}, {0, 1, 11, 7}, {1, 2, 9, 6}},
			[]uint16{0x488d, 0xc909, 0x6814},
		},
		{
			"one-link-21",
			[]uint16{0x43b1, 0x0},
			[]Link{{0, 1, 10, 1}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x4c3f, 0xb24c, 0xa15a, 0xd196},
			[]Link{{0, 1, 2, 1}, {0, 2, 2, 9}, {0, 3, 13, 12}},
			[]uint16{0x481b, 0xb24c, 0xa148, 0xd196},
		},
		{
			"directed-cycle-23",
			[]uint16{0x31e2, 0xbd1e, 0x9910, 0x9c73},
			[]Link{{0, 1, 2, 6}, {1, 2, 14, 6}, {2, 0, 9, 6}, {2, 3, 3, 8}},
			[]uint16{0x20e2, 0xb404, 0x8910, 0x9c73},
		},
		{
			"self-port-24",
			[]uint16{0x6c9b, 0xd1b1},
			[]Link{{1, 1, 13, 5}},
			[]uint16{0x6c9b, 0x1000},
		},
		{
			"chain-back-25",
			[]uint16{0xa97b, 0xf9d4, 0x5d7d, 0x22b2, 0xa579},
			[]Link{{3, 4, 12, 5}, {2, 3, 12, 8}, {1, 2, 6, 4}, {0, 1, 6, 1}},
			[]uint16{0xa97b, 0xf9d4, 0x5d7d, 0x22b2, 0xa579},
		},
		{
			"split-family-26",
			[]uint16{0x291b, 0xa2df, 0x33f7, 0x6c14, 0xc0ad, 0x392d},
			[]Link{{0, 1, 11, 3}, {2, 3, 10, 8}, {3, 4, 1, 13}},
			[]uint16{0x291b, 0xa2d0, 0x33f7, 0x4c14, 0xc0ad, 0x392d},
		},
		{
			"two-labels-27",
			[]uint16{0x1fb9, 0x739f, 0xef06},
			[]Link{{0, 1, 9, 14}, {0, 1, 13, 15}, {1, 2, 3, 0}},
			[]uint16{0x1fb9, 0x739f, 0xef06},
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
