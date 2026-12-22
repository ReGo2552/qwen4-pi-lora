package facetstrip

import (
	"context"
	"slices"
	"testing"
)

func TestUnpublishedComponents(t *testing.T) {
	rows := []struct {
		name    string
		initial []uint16
		links   []Link
		want    []uint16
	}{
		{
			"one-link-0",
			[]uint16{0x6f48, 0x9774},
			[]Link{{0, 1, 14, 0}},
			[]uint16{0x400, 0x8000},
		},
		{
			"fork-1",
			[]uint16{0xe6f6, 0x3808, 0x4fb4, 0x12a5},
			[]Link{{0, 1, 5, 6}, {0, 2, 7, 6}, {0, 3, 8, 11}},
			[]uint16{0x22, 0x2000, 0x110, 0x84},
		},
		{
			"directed-cycle-2",
			[]uint16{0x8011, 0xd924, 0x5982, 0x91d7},
			[]Link{{0, 1, 7, 1}, {1, 2, 3, 8}, {2, 0, 1, 8}, {2, 3, 13, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x3dc5, 0x1409},
			[]Link{{1, 1, 1, 5}},
			[]uint16{0x3dc5, 0x0},
		},
		{
			"chain-back-4",
			[]uint16{0x394, 0xef6e, 0x3a48, 0x7838, 0x7355},
			[]Link{{3, 4, 10, 2}, {2, 3, 8, 1}, {1, 2, 13, 8}, {0, 1, 5, 10}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-5",
			[]uint16{0xe6b8, 0xab39, 0x5387, 0xae9c, 0x9a23, 0x98cd},
			[]Link{{0, 1, 12, 2}, {2, 3, 13, 11}, {3, 4, 5, 14}},
			[]uint16{0x6610, 0x8820, 0x81, 0x810, 0x9000, 0x98cd},
		},
		{
			"two-labels-6",
			[]uint16{0xda25, 0x985d, 0x7219},
			[]Link{{0, 1, 6, 9}, {0, 1, 13, 1}, {1, 2, 9, 15}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-7",
			[]uint16{0x729d, 0x2e16},
			[]Link{{0, 1, 15, 15}},
			[]uint16{0x88, 0x2600},
		},
		{
			"fork-8",
			[]uint16{0x3a9f, 0xe6ba, 0x22ae, 0x3db7},
			[]Link{{0, 1, 9, 11}, {0, 2, 5, 12}, {0, 3, 6, 10}},
			[]uint16{0x2, 0x2220, 0x2220, 0x800},
		},
		{
			"directed-cycle-9",
			[]uint16{0x435b, 0x279d, 0x3035, 0x4b38},
			[]Link{{0, 1, 12, 10}, {1, 2, 2, 5}, {2, 0, 9, 0}, {2, 3, 7, 3}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-10",
			[]uint16{0xed0d, 0x0},
			[]Link{{1, 1, 5, 8}},
			[]uint16{0xed0d, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x5b17, 0xcb1e, 0x98d9, 0x5e2e, 0xfc2e},
			[]Link{{3, 4, 5, 12}, {2, 3, 10, 0}, {1, 2, 12, 9}, {0, 1, 3, 11}},
			[]uint16{0x2, 0x10, 0x40, 0x800, 0x8000},
		},
		{
			"split-family-12",
			[]uint16{0x4046, 0xb10e, 0x76f8, 0x3245, 0xe543, 0x54f8},
			[]Link{{0, 1, 11, 11}, {2, 3, 4, 9}, {3, 4, 5, 4}},
			[]uint16{0x44, 0x1100, 0x30, 0x40, 0x4400, 0x54f8},
		},
		{
			"two-labels-13",
			[]uint16{0xfc6b, 0x5fdc, 0xba56},
			[]Link{{0, 1, 15, 3}, {0, 1, 14, 3}, {1, 2, 4, 14}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-14",
			[]uint16{0x115a, 0xbcb0},
			[]Link{{0, 1, 13, 2}},
			[]uint16{0x15a, 0xbca0},
		},
		{
			"fork-15",
			[]uint16{0x31a5, 0x346a, 0xcc24, 0x7d67},
			[]Link{{0, 1, 2, 15}, {0, 2, 15, 14}, {0, 3, 15, 5}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-16",
			[]uint16{0x3a8a, 0x95e8, 0x4ba8, 0xf9fd},
			[]Link{{0, 1, 4, 7}, {1, 2, 5, 15}, {2, 0, 11, 1}, {2, 3, 11, 10}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-17",
			[]uint16{0x75ca, 0x30ea},
			[]Link{{1, 1, 4, 2}},
			[]uint16{0x75ca, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0x202f, 0x7871, 0x588c, 0xc515, 0xdecf},
			[]Link{{3, 4, 2, 14}, {2, 3, 3, 12}, {1, 2, 6, 11}, {0, 1, 2, 4}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-19",
			[]uint16{0x26ec, 0x2a21, 0xb073, 0x8971, 0x2c19, 0xfc24},
			[]Link{{0, 1, 9, 12}, {2, 3, 12, 2}, {3, 4, 3, 13}},
			[]uint16{0x2a8, 0x2a00, 0x0, 0x0, 0x0, 0xfc24},
		},
		{
			"two-labels-20",
			[]uint16{0x932c, 0x77eb, 0x45a},
			[]Link{{0, 1, 5, 7}, {0, 1, 13, 12}, {1, 2, 9, 4}},
			[]uint16{0x4, 0x40, 0x400},
		},
		{
			"one-link-21",
			[]uint16{0xcacf, 0x0},
			[]Link{{0, 1, 6, 15}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xbfb1, 0x6ceb, 0xd2e0, 0xc78c},
			[]Link{{0, 1, 6, 10}, {0, 2, 10, 11}, {0, 3, 7, 0}},
			[]uint16{0x20, 0x400, 0x8000, 0x100},
		},
		{
			"directed-cycle-23",
			[]uint16{0xb9bc, 0x10bf, 0x4e5, 0xefa1},
			[]Link{{0, 1, 7, 11}, {1, 2, 12, 11}, {2, 0, 15, 14}, {2, 3, 14, 6}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x41cd, 0x7f06},
			[]Link{{1, 1, 4, 1}},
			[]uint16{0x41cd, 0x0},
		},
		{
			"chain-back-25",
			[]uint16{0x8712, 0xcb90, 0x6dc, 0xae2d, 0xe9d5},
			[]Link{{3, 4, 1, 4}, {2, 3, 4, 1}, {1, 2, 0, 1}, {0, 1, 15, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-26",
			[]uint16{0xd078, 0xbafd, 0x9dd3, 0xf003, 0xa703, 0x86cf},
			[]Link{{0, 1, 2, 5}, {2, 3, 5, 5}, {3, 4, 9, 11}},
			[]uint16{0x70, 0x8a00, 0x0, 0x0, 0x0, 0x86cf},
		},
		{
			"two-labels-27",
			[]uint16{0x82f4, 0xa3e2, 0xa627},
			[]Link{{0, 1, 5, 12}, {0, 1, 12, 14}, {1, 2, 7, 7}},
			[]uint16{0x0, 0x0, 0x0},
		},
	}
	for _, r := range rows {
		for _, w := range []int{-1, 1, 2, 6} {
			p, e := Resolve(context.Background(), Book{r.initial, r.links}, w, nil)
			if e != nil || !slices.Equal(p, r.want) {
				t.Fatalf("%s width=%d: %x != %x, err %v", r.name, w, p, r.want, e)
			}
		}
		reversed := slices.Clone(r.links)
		slices.Reverse(reversed)
		got, e := Resolve(context.Background(), Book{r.initial, reversed}, 3, nil)
		if e != nil || !slices.Equal(got, r.want) {
			t.Fatalf("%s changed when graph edge presentation order changed", r.name)
		}
	}
}
