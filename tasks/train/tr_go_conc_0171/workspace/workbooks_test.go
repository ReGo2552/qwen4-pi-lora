package cupdither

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
			[]uint16{0xd815, 0xedf0},
			[]Link{{0, 1, 2, 5}},
			[]uint16{0x5800, 0xe880},
		},
		{
			"fork-1",
			[]uint16{0xff29, 0x9726, 0xd373, 0xea72},
			[]Link{{0, 1, 6, 4}, {0, 2, 2, 8}, {0, 3, 1, 9}},
			[]uint16{0x7e28, 0x1726, 0xd260, 0x6a60},
		},
		{
			"directed-cycle-2",
			[]uint16{0x2c7e, 0x235e, 0xc3bb, 0xeb26},
			[]Link{{0, 1, 3, 5}, {1, 2, 1, 10}, {2, 0, 2, 10}, {2, 3, 12, 3}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0xb632, 0xb091},
			[]Link{{1, 1, 11, 8}},
			[]uint16{0xb632, 0x10},
		},
		{
			"chain-back-4",
			[]uint16{0x2169, 0x852f, 0x7aab, 0xe9e1, 0x9697},
			[]Link{{3, 4, 5, 12}, {2, 3, 7, 4}, {1, 2, 15, 14}, {0, 1, 10, 12}},
			[]uint16{0x2169, 0x50f, 0x7aa8, 0xe8e0, 0x617},
		},
		{
			"split-family-5",
			[]uint16{0xe015, 0xfec, 0xf571, 0x841e, 0xe531, 0xfd06},
			[]Link{{0, 1, 14, 4}, {2, 3, 5, 15}, {3, 4, 10, 10}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0, 0xfd06},
		},
		{
			"two-labels-6",
			[]uint16{0xddb6, 0x42ee, 0xc0a9},
			[]Link{{0, 1, 13, 12}, {0, 1, 13, 12}, {1, 2, 0, 0}},
			[]uint16{0xc080, 0x4080, 0x1},
		},
		{
			"one-link-7",
			[]uint16{0xd822, 0x73aa},
			[]Link{{0, 1, 0, 6}},
			[]uint16{0x1002, 0x5008},
		},
		{
			"fork-8",
			[]uint16{0xf91e, 0xc97f, 0xfc21, 0xa57f},
			[]Link{{0, 1, 15, 7}, {0, 2, 14, 1}, {0, 3, 5, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0xdd4b, 0xca01, 0x7d30, 0x221c},
			[]Link{{0, 1, 2, 0}, {1, 2, 12, 0}, {2, 0, 1, 9}, {2, 3, 2, 0}},
			[]uint16{0x5c48, 0xca00, 0x7820, 0x2208},
		},
		{
			"self-port-10",
			[]uint16{0xed65, 0x0},
			[]Link{{1, 1, 6, 4}},
			[]uint16{0xed65, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x79da, 0x9b8f, 0x2bb5, 0x77e5, 0xd522},
			[]Link{{3, 4, 0, 5}, {2, 3, 7, 6}, {1, 2, 14, 9}, {0, 1, 4, 5}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x63f3, 0xced8, 0x1e96, 0x54f5, 0x69f3, 0x122f},
			[]Link{{0, 1, 10, 1}, {2, 3, 1, 10}, {3, 4, 2, 4}},
			[]uint16{0x373, 0xced8, 0x1616, 0x4080, 0x68e0, 0x122f},
		},
		{
			"two-labels-13",
			[]uint16{0xf7db, 0xa4a0, 0xf925},
			[]Link{{0, 1, 1, 1}, {0, 1, 1, 13}, {1, 2, 5, 8}},
			[]uint16{0x77da, 0xa4a0, 0x125},
		},
		{
			"one-link-14",
			[]uint16{0x5906, 0xa928},
			[]Link{{0, 1, 1, 0}},
			[]uint16{0x5906, 0xa928},
		},
		{
			"fork-15",
			[]uint16{0x4dbe, 0x2c6b, 0x66df, 0xe062},
			[]Link{{0, 1, 15, 0}, {0, 2, 7, 8}, {0, 3, 3, 8}},
			[]uint16{0x4880, 0x3, 0x66c8, 0xc000},
		},
		{
			"directed-cycle-16",
			[]uint16{0xa630, 0x27e8, 0x71b8, 0xcfc7},
			[]Link{{0, 1, 12, 8}, {1, 2, 6, 5}, {2, 0, 6, 8}, {2, 3, 2, 1}},
			[]uint16{0x2620, 0x26a0, 0x70a8, 0xc880},
		},
		{
			"self-port-17",
			[]uint16{0x627c, 0xf88f},
			[]Link{{1, 1, 8, 0}},
			[]uint16{0x627c, 0x6880},
		},
		{
			"chain-back-18",
			[]uint16{0xb0a1, 0x4a31, 0xbe0, 0xd636, 0xfb14},
			[]Link{{3, 4, 7, 10}, {2, 3, 2, 0}, {1, 2, 1, 9}, {0, 1, 5, 11}},
			[]uint16{0x1, 0x4800, 0x220, 0x220, 0x8000},
		},
		{
			"split-family-19",
			[]uint16{0xe007, 0xbd45, 0x1bc4, 0xec6d, 0x3754, 0xbd41},
			[]Link{{0, 1, 11, 8}, {2, 3, 12, 4}, {3, 4, 11, 8}},
			[]uint16{0xe006, 0xad44, 0x1ac0, 0xec68, 0x3754, 0xbd41},
		},
		{
			"two-labels-20",
			[]uint16{0x73dc, 0xaf9, 0x1ece},
			[]Link{{0, 1, 8, 9}, {0, 1, 2, 3}, {1, 2, 4, 2}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x7cab, 0x0},
			[]Link{{0, 1, 1, 13}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x13fb, 0xe643, 0xddff, 0x5caf},
			[]Link{{0, 1, 11, 5}, {0, 2, 15, 4}, {0, 3, 1, 14}},
			[]uint16{0x137a, 0xe640, 0x5dff, 0x4880},
		},
		{
			"directed-cycle-23",
			[]uint16{0x28c, 0x56ee, 0x952f, 0x784},
			[]Link{{0, 1, 0, 9}, {1, 2, 13, 11}, {2, 0, 0, 10}, {2, 3, 15, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0xa2c7, 0x5cae},
			[]Link{{1, 1, 3, 4}},
			[]uint16{0xa2c7, 0x4880},
		},
		{
			"chain-back-25",
			[]uint16{0x36eb, 0xa936, 0x7658, 0x412, 0xb7a1},
			[]Link{{3, 4, 1, 4}, {2, 3, 12, 12}, {1, 2, 6, 0}, {0, 1, 2, 8}},
			[]uint16{0x32a0, 0x2020, 0x4400, 0x400, 0x3380},
		},
		{
			"split-family-26",
			[]uint16{0x8711, 0x1e74, 0x3e06, 0x8a9d, 0xd048, 0x2ab0},
			[]Link{{0, 1, 3, 11}, {2, 3, 10, 14}, {3, 4, 6, 8}},
			[]uint16{0x0, 0x0, 0x1004, 0x208, 0x5048, 0x2ab0},
		},
		{
			"two-labels-27",
			[]uint16{0x45de, 0x5ffb, 0x3e90},
			[]Link{{0, 1, 1, 4}, {0, 1, 11, 12}, {1, 2, 12, 0}},
			[]uint16{0x45de, 0x5ee8, 0x3e80},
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
