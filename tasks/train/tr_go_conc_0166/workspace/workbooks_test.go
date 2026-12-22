package tramcards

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
			[]uint16{0x2dc1, 0xa1e6},
			[]Link{{0, 1, 0, 0}},
			[]uint16{0x21c0, 0x21c0},
		},
		{
			"fork-1",
			[]uint16{0x5bb2, 0xda9d, 0x8fa, 0x7ce2},
			[]Link{{0, 1, 1, 13}, {0, 2, 7, 11}, {0, 3, 9, 12}},
			[]uint16{0x5bb2, 0xda9d, 0x8fa, 0x7ce2},
		},
		{
			"directed-cycle-2",
			[]uint16{0x189c, 0x3060, 0xd02a, 0xb89e},
			[]Link{{0, 1, 8, 6}, {1, 2, 15, 5}, {2, 0, 10, 14}, {2, 3, 8, 6}},
			[]uint16{0x81c, 0x2040, 0x1020, 0xa09e},
		},
		{
			"self-port-3",
			[]uint16{0x857d, 0x68af},
			[]Link{{1, 1, 0, 1}},
			[]uint16{0x857d, 0x68af},
		},
		{
			"chain-back-4",
			[]uint16{0x43f1, 0xf7a0, 0x7739, 0x44a8, 0xc88d},
			[]Link{{3, 4, 3, 14}, {2, 3, 1, 4}, {1, 2, 6, 14}, {0, 1, 0, 4}},
			[]uint16{0x43f0, 0xf7a0, 0x7739, 0x44a8, 0xc88d},
		},
		{
			"split-family-5",
			[]uint16{0x6c8d, 0xe4a0, 0x5f5e, 0x5078, 0x7e38, 0xefcd},
			[]Link{{0, 1, 14, 11}, {2, 3, 3, 0}, {3, 4, 10, 12}},
			[]uint16{0x4881, 0xe420, 0xa0e, 0x5070, 0x7e38, 0xefcd},
		},
		{
			"two-labels-6",
			[]uint16{0x59ed, 0x5739, 0x2470},
			[]Link{{0, 1, 9, 12}, {0, 1, 2, 13}, {1, 2, 0, 14}},
			[]uint16{0x59ed, 0x5739, 0x2470},
		},
		{
			"one-link-7",
			[]uint16{0xbded, 0xf727},
			[]Link{{0, 1, 5, 3}},
			[]uint16{0xbded, 0xf727},
		},
		{
			"fork-8",
			[]uint16{0x3430, 0x1170, 0xb794, 0x2ac2},
			[]Link{{0, 1, 14, 3}, {0, 2, 15, 3}, {0, 3, 5, 12}},
			[]uint16{0x2420, 0x1110, 0x1210, 0x2ac2},
		},
		{
			"directed-cycle-9",
			[]uint16{0xe8b3, 0x5973, 0xfa6e, 0x1b2d},
			[]Link{{0, 1, 8, 6}, {1, 2, 8, 7}, {2, 0, 7, 10}, {2, 3, 7, 9}},
			[]uint16{0xe8b3, 0x5973, 0xfa6e, 0x1b2d},
		},
		{
			"self-port-10",
			[]uint16{0xbf7c, 0x0},
			[]Link{{1, 1, 0, 13}},
			[]uint16{0xbf7c, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x3bb1, 0xe875, 0xf9eb, 0x6252, 0x3afa},
			[]Link{{3, 4, 14, 1}, {2, 3, 9, 10}, {1, 2, 8, 9}, {0, 1, 12, 7}},
			[]uint16{0x33b1, 0xe875, 0xf9eb, 0x6250, 0x38b8},
		},
		{
			"split-family-12",
			[]uint16{0x76f1, 0x420e, 0x29b3, 0x8f36, 0xf946, 0x467a},
			[]Link{{0, 1, 6, 4}, {2, 3, 2, 15}, {3, 4, 3, 12}},
			[]uint16{0x36f1, 0x420e, 0x29b3, 0x8f36, 0xf946, 0x467a},
		},
		{
			"two-labels-13",
			[]uint16{0xff64, 0xbd96, 0xe63},
			[]Link{{0, 1, 4, 3}, {0, 1, 4, 2}, {1, 2, 2, 12}},
			[]uint16{0xff64, 0xbd96, 0xe63},
		},
		{
			"one-link-14",
			[]uint16{0xfb54, 0xc15c},
			[]Link{{0, 1, 6, 10}},
			[]uint16{0xfb54, 0xc15c},
		},
		{
			"fork-15",
			[]uint16{0x4cc7, 0xf555, 0x2c35, 0x3db9},
			[]Link{{0, 1, 4, 5}, {0, 2, 7, 3}, {0, 3, 1, 14}},
			[]uint16{0x4cc7, 0xf555, 0x2c35, 0x3db9},
		},
		{
			"directed-cycle-16",
			[]uint16{0xf94e, 0xd3d9, 0x16d6, 0x485d},
			[]Link{{0, 1, 5, 11}, {1, 2, 11, 9}, {2, 0, 10, 11}, {2, 3, 6, 15}},
			[]uint16{0xf94e, 0xd3d9, 0x16d6, 0x485d},
		},
		{
			"self-port-17",
			[]uint16{0xc4c9, 0xddd1},
			[]Link{{1, 1, 13, 4}},
			[]uint16{0xc4c9, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x48ce, 0x6b47, 0xe823, 0x3680, 0x346},
			[]Link{{3, 4, 4, 14}, {2, 3, 11, 2}, {1, 2, 10, 6}, {0, 1, 4, 12}},
			[]uint16{0x48ce, 0x6047, 0xe803, 0x3680, 0x346},
		},
		{
			"split-family-19",
			[]uint16{0xeae4, 0x6b79, 0x2f1d, 0xc6cb, 0xff38, 0x3569},
			[]Link{{0, 1, 9, 14}, {2, 3, 4, 14}, {3, 4, 9, 15}},
			[]uint16{0xeae4, 0x6b79, 0x2f1d, 0xc6cb, 0xff38, 0x3569},
		},
		{
			"two-labels-20",
			[]uint16{0x4145, 0x921a, 0x433d},
			[]Link{{0, 1, 10, 7}, {0, 1, 15, 15}, {1, 2, 11, 11}},
			[]uint16{0x5, 0x8002, 0x4001},
		},
		{
			"one-link-21",
			[]uint16{0xdb22, 0x0},
			[]Link{{0, 1, 6, 10}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x7dcb, 0x489b, 0x99c4, 0xde4d},
			[]Link{{0, 1, 2, 5}, {0, 2, 14, 6}, {0, 3, 0, 13}},
			[]uint16{0x758b, 0x489b, 0x99c4, 0xde4d},
		},
		{
			"directed-cycle-23",
			[]uint16{0x5e78, 0x1382, 0x8494, 0x6225},
			[]Link{{0, 1, 12, 7}, {1, 2, 11, 9}, {2, 0, 10, 7}, {2, 3, 2, 15}},
			[]uint16{0x5e38, 0x1382, 0x8494, 0x6225},
		},
		{
			"self-port-24",
			[]uint16{0xaedb, 0x750e},
			[]Link{{1, 1, 0, 6}},
			[]uint16{0xaedb, 0x750e},
		},
		{
			"chain-back-25",
			[]uint16{0x4a16, 0x605b, 0x862f, 0x55ee, 0x302},
			[]Link{{3, 4, 0, 10}, {2, 3, 6, 10}, {1, 2, 14, 4}, {0, 1, 0, 8}},
			[]uint16{0x4a16, 0x5b, 0x802f, 0x55ee, 0x302},
		},
		{
			"split-family-26",
			[]uint16{0xf0d1, 0x5362, 0xf5b2, 0x59dd, 0x313b, 0xc38},
			[]Link{{0, 1, 3, 8}, {2, 3, 11, 0}, {3, 4, 2, 5}},
			[]uint16{0xf0d1, 0x5362, 0x31a2, 0x118d, 0x313b, 0xc38},
		},
		{
			"two-labels-27",
			[]uint16{0xd056, 0x3b4d, 0x9a8f},
			[]Link{{0, 1, 1, 15}, {0, 1, 2, 10}, {1, 2, 8, 5}},
			[]uint16{0xd056, 0x3b4d, 0x9a8f},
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
