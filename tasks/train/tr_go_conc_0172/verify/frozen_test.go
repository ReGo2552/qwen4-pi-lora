package cogscript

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
			[]uint16{0x8c09, 0xc167},
			[]Link{{0, 1, 4, 8}},
			[]uint16{0x8c09, 0xc167},
		},
		{
			"fork-1",
			[]uint16{0xdffb, 0xaeb, 0xfead, 0xfa64},
			[]Link{{0, 1, 12, 3}, {0, 2, 5, 7}, {0, 3, 0, 13}},
			[]uint16{0xcfbb, 0xaeb, 0xfead, 0xfa64},
		},
		{
			"directed-cycle-2",
			[]uint16{0xd006, 0xb3d3, 0xd3ba, 0x14a0},
			[]Link{{0, 1, 1, 5}, {1, 2, 2, 12}, {2, 0, 8, 13}, {2, 3, 7, 7}},
			[]uint16{0xd006, 0x33d3, 0xc01a, 0x14a0},
		},
		{
			"self-port-3",
			[]uint16{0xe0e6, 0xb518},
			[]Link{{1, 1, 8, 12}},
			[]uint16{0xe0e6, 0xb518},
		},
		{
			"chain-back-4",
			[]uint16{0xb3a3, 0xbeb1, 0xe8fe, 0x6afd, 0x8caf},
			[]Link{{3, 4, 1, 10}, {2, 3, 7, 12}, {1, 2, 11, 14}, {0, 1, 3, 3}},
			[]uint16{0xb3a3, 0xbab1, 0xe8fe, 0x6afd, 0x8caf},
		},
		{
			"split-family-5",
			[]uint16{0xab61, 0x3478, 0x551b, 0xe136, 0x557a, 0xacac},
			[]Link{{0, 1, 6, 8}, {2, 3, 2, 4}, {3, 4, 14, 10}},
			[]uint16{0xab61, 0x3478, 0x551b, 0xe136, 0x557a, 0xacac},
		},
		{
			"two-labels-6",
			[]uint16{0xe679, 0x5e0c, 0x34a1},
			[]Link{{0, 1, 0, 15}, {0, 1, 11, 11}, {1, 2, 2, 15}},
			[]uint16{0xe679, 0x5e0c, 0x34a1},
		},
		{
			"one-link-7",
			[]uint16{0x597d, 0xbad0},
			[]Link{{0, 1, 4, 12}},
			[]uint16{0x597d, 0xbad0},
		},
		{
			"fork-8",
			[]uint16{0x4ee, 0xe6e9, 0xa8fd, 0x452b},
			[]Link{{0, 1, 5, 2}, {0, 2, 7, 11}, {0, 3, 6, 14}},
			[]uint16{0x4ae, 0xe2e9, 0xa8fd, 0x452b},
		},
		{
			"directed-cycle-9",
			[]uint16{0xc336, 0x3922, 0x7e6d, 0xc18b},
			[]Link{{0, 1, 1, 13}, {1, 2, 1, 8}, {2, 0, 15, 0}, {2, 3, 6, 6}},
			[]uint16{0xc120, 0x3120, 0x3048, 0xc18b},
		},
		{
			"self-port-10",
			[]uint16{0x85e2, 0x0},
			[]Link{{1, 1, 12, 8}},
			[]uint16{0x85e2, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0xfaa1, 0x880d, 0xfdab, 0x462c, 0x53e1},
			[]Link{{3, 4, 0, 11}, {2, 3, 3, 15}, {1, 2, 4, 7}, {0, 1, 5, 11}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x38a9, 0x7813, 0x279f, 0x9b00, 0xca44, 0xa462},
			[]Link{{0, 1, 8, 2}, {2, 3, 15, 6}, {3, 4, 13, 11}},
			[]uint16{0x38a1, 0x6813, 0x279f, 0x9b00, 0xca44, 0xa462},
		},
		{
			"two-labels-13",
			[]uint16{0xed94, 0xf02, 0xfdd2},
			[]Link{{0, 1, 11, 13}, {0, 1, 14, 15}, {1, 2, 15, 6}},
			[]uint16{0xed94, 0xf02, 0xfdd2},
		},
		{
			"one-link-14",
			[]uint16{0xc9f, 0x83c7},
			[]Link{{0, 1, 4, 15}},
			[]uint16{0xc9f, 0x83c7},
		},
		{
			"fork-15",
			[]uint16{0x59a5, 0x1404, 0x78e8, 0xe54f},
			[]Link{{0, 1, 0, 12}, {0, 2, 1, 5}, {0, 3, 13, 13}},
			[]uint16{0x59a5, 0x1404, 0x78e8, 0xe54f},
		},
		{
			"directed-cycle-16",
			[]uint16{0xc0fd, 0x9ed, 0xbe23, 0x512a},
			[]Link{{0, 1, 14, 2}, {1, 2, 1, 4}, {2, 0, 4, 1}, {2, 3, 6, 12}},
			[]uint16{0xc0fd, 0x1ed, 0xbe23, 0x512a},
		},
		{
			"self-port-17",
			[]uint16{0x184e, 0x1410},
			[]Link{{1, 1, 13, 11}},
			[]uint16{0x184e, 0x0},
		},
		{
			"chain-back-18",
			[]uint16{0xcc66, 0xbdd6, 0xb379, 0x47d5, 0xcffa},
			[]Link{{3, 4, 1, 5}, {2, 3, 14, 7}, {1, 2, 0, 9}, {0, 1, 2, 1}},
			[]uint16{0xcc66, 0x3996, 0xb379, 0x47d5, 0xcf7a},
		},
		{
			"split-family-19",
			[]uint16{0xca07, 0x38fb, 0xe98e, 0xc160, 0xf751, 0xfd97},
			[]Link{{0, 1, 0, 13}, {2, 3, 6, 6}, {3, 4, 0, 10}},
			[]uint16{0xca07, 0x38fb, 0xe98e, 0xc160, 0xf751, 0xfd97},
		},
		{
			"two-labels-20",
			[]uint16{0x5360, 0xae2a, 0xbf2d},
			[]Link{{0, 1, 12, 3}, {0, 1, 7, 1}, {1, 2, 4, 11}},
			[]uint16{0x4300, 0x8c00, 0xbf2d},
		},
		{
			"one-link-21",
			[]uint16{0x39b4, 0x0},
			[]Link{{0, 1, 0, 14}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0xc6f3, 0xb07, 0xb5b3, 0x4f3c},
			[]Link{{0, 1, 6, 14}, {0, 2, 9, 8}, {0, 3, 11, 3}},
			[]uint16{0xc6f3, 0xb07, 0xb5b3, 0x4f3c},
		},
		{
			"directed-cycle-23",
			[]uint16{0xe4ef, 0x373b, 0x446b, 0x1fdc},
			[]Link{{0, 1, 12, 13}, {1, 2, 6, 11}, {2, 0, 9, 1}, {2, 3, 5, 11}},
			[]uint16{0x20cb, 0x240b, 0x440b, 0x1d9c},
		},
		{
			"self-port-24",
			[]uint16{0xb9c0, 0x3c3d},
			[]Link{{1, 1, 0, 15}},
			[]uint16{0xb9c0, 0x3c3d},
		},
		{
			"chain-back-25",
			[]uint16{0x3b2f, 0xf0c5, 0xb357, 0xb67c, 0x36cd},
			[]Link{{3, 4, 6, 2}, {2, 3, 12, 14}, {1, 2, 15, 7}, {0, 1, 1, 5}},
			[]uint16{0x3b2f, 0xf0c5, 0xb254, 0xb254, 0x26cd},
		},
		{
			"split-family-26",
			[]uint16{0x495, 0x4d40, 0x810c, 0x3fe, 0x6b89, 0x397a},
			[]Link{{0, 1, 14, 5}, {2, 3, 2, 10}, {3, 4, 11, 9}},
			[]uint16{0x495, 0x4d40, 0x810c, 0x3fe, 0x6b89, 0x397a},
		},
		{
			"two-labels-27",
			[]uint16{0xe51a, 0x117c, 0xecfa},
			[]Link{{0, 1, 11, 12}, {0, 1, 1, 9}, {1, 2, 9, 14}},
			[]uint16{0xe518, 0x117c, 0xecfa},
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
