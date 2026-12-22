package laddertabs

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
			[]uint16{0xbb5, 0x2b9b},
			[]Link{{0, 1, 9, 14}},
			[]uint16{0xbb5, 0x2b9b},
		},
		{
			"fork-1",
			[]uint16{0x91fb, 0x61a6, 0xa478, 0xa856},
			[]Link{{0, 1, 10, 2}, {0, 2, 9, 1}, {0, 3, 15, 0}},
			[]uint16{0x91fb, 0x61a6, 0xa478, 0xa856},
		},
		{
			"directed-cycle-2",
			[]uint16{0x6bc8, 0xabfc, 0x6e44, 0xa911},
			[]Link{{0, 1, 0, 3}, {1, 2, 2, 6}, {2, 0, 13, 15}, {2, 3, 2, 3}},
			[]uint16{0xbc8, 0x2270, 0x2e04, 0x2910},
		},
		{
			"self-port-3",
			[]uint16{0xd4de, 0x1f1f},
			[]Link{{1, 1, 15, 2}},
			[]uint16{0xd4de, 0xa15},
		},
		{
			"chain-back-4",
			[]uint16{0xbcc4, 0x4aed, 0x267b, 0x8f74, 0x7a32},
			[]Link{{3, 4, 5, 11}, {2, 3, 15, 1}, {1, 2, 12, 0}, {0, 1, 4, 5}},
			[]uint16{0xbcc4, 0x4aed, 0x267b, 0x8f24, 0x7a32},
		},
		{
			"split-family-5",
			[]uint16{0xdba8, 0x99a8, 0x8e59, 0xe7ca, 0xf8f5, 0x7a7f},
			[]Link{{0, 1, 11, 13}, {2, 3, 5, 11}, {3, 4, 11, 6}},
			[]uint16{0x5b28, 0x91a8, 0x8e59, 0xe7ca, 0xf8f5, 0x7a7f},
		},
		{
			"two-labels-6",
			[]uint16{0x5e9, 0xfcaf, 0x686f},
			[]Link{{0, 1, 15, 5}, {0, 1, 15, 13}, {1, 2, 15, 8}},
			[]uint16{0x5e9, 0xfcaf, 0x686f},
		},
		{
			"one-link-7",
			[]uint16{0xbaf2, 0x786f},
			[]Link{{0, 1, 13, 6}},
			[]uint16{0xbaf2, 0x786f},
		},
		{
			"fork-8",
			[]uint16{0x233c, 0x3858, 0x3771, 0xfa91},
			[]Link{{0, 1, 2, 15}, {0, 2, 2, 13}, {0, 3, 2, 14}},
			[]uint16{0x2034, 0x850, 0x470, 0xa10},
		},
		{
			"directed-cycle-9",
			[]uint16{0xb487, 0xfcc7, 0x58e9, 0x2ad4},
			[]Link{{0, 1, 12, 13}, {1, 2, 1, 3}, {2, 0, 12, 0}, {2, 3, 12, 7}},
			[]uint16{0xb487, 0xfcc7, 0x58e9, 0x2ad4},
		},
		{
			"self-port-10",
			[]uint16{0x45c0, 0x0},
			[]Link{{1, 1, 13, 9}},
			[]uint16{0x45c0, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x382d, 0xad9a, 0xea02, 0xa431, 0x7528},
			[]Link{{3, 4, 6, 15}, {2, 3, 12, 1}, {1, 2, 13, 15}, {0, 1, 8, 4}},
			[]uint16{0x382d, 0x992, 0xea02, 0xa431, 0x7528},
		},
		{
			"split-family-12",
			[]uint16{0xb345, 0x134d, 0x7921, 0xb756, 0xbd4f, 0x2d0c},
			[]Link{{0, 1, 15, 14}, {2, 3, 0, 14}, {3, 4, 3, 9}},
			[]uint16{0xb345, 0x134d, 0x7921, 0xb756, 0xbd4f, 0x2d0c},
		},
		{
			"two-labels-13",
			[]uint16{0x2cfc, 0xace0, 0xd8da},
			[]Link{{0, 1, 3, 11}, {0, 1, 0, 11}, {1, 2, 12, 4}},
			[]uint16{0x2cfc, 0xace0, 0xd8da},
		},
		{
			"one-link-14",
			[]uint16{0x5c5a, 0x603d},
			[]Link{{0, 1, 14, 8}},
			[]uint16{0x4442, 0x203c},
		},
		{
			"fork-15",
			[]uint16{0x17e6, 0x13d5, 0x1c3f, 0x79bc},
			[]Link{{0, 1, 6, 1}, {0, 2, 12, 1}, {0, 3, 12, 6}},
			[]uint16{0x17e6, 0x13d5, 0x1c3f, 0x79bc},
		},
		{
			"directed-cycle-16",
			[]uint16{0x93b6, 0xd62f, 0xf5d, 0x50dc},
			[]Link{{0, 1, 0, 7}, {1, 2, 12, 6}, {2, 0, 9, 2}, {2, 3, 9, 4}},
			[]uint16{0x93b6, 0xd62f, 0xf5d, 0x50dc},
		},
		{
			"self-port-17",
			[]uint16{0x2674, 0x303d},
			[]Link{{1, 1, 8, 6}},
			[]uint16{0x2674, 0x1},
		},
		{
			"chain-back-18",
			[]uint16{0x339a, 0xc9b7, 0x7384, 0xcb31, 0x6dd1},
			[]Link{{3, 4, 15, 14}, {2, 3, 12, 0}, {1, 2, 9, 13}, {0, 1, 15, 12}},
			[]uint16{0x339a, 0xc9b7, 0x7384, 0xcb31, 0x6dd1},
		},
		{
			"split-family-19",
			[]uint16{0xdd1d, 0x2a31, 0x48e1, 0xfe4e, 0x1eb9, 0x1eb5},
			[]Link{{0, 1, 9, 1}, {2, 3, 6, 12}, {3, 4, 13, 10}},
			[]uint16{0xdd1d, 0x2a31, 0x48e1, 0xfe4e, 0x1eb9, 0x1eb5},
		},
		{
			"two-labels-20",
			[]uint16{0xe149, 0x5150, 0x7e02},
			[]Link{{0, 1, 8, 6}, {0, 1, 6, 4}, {1, 2, 9, 11}},
			[]uint16{0xc048, 0x5040, 0x7e00},
		},
		{
			"one-link-21",
			[]uint16{0xcbf4, 0x0},
			[]Link{{0, 1, 3, 4}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x875f, 0xe2b2, 0x5156, 0xd969},
			[]Link{{0, 1, 0, 11}, {0, 2, 1, 11}, {0, 3, 9, 0}},
			[]uint16{0x875f, 0xe2b2, 0x5156, 0xd969},
		},
		{
			"directed-cycle-23",
			[]uint16{0x7ca4, 0x4587, 0xd6f0, 0xe17},
			[]Link{{0, 1, 7, 6}, {1, 2, 10, 4}, {2, 0, 4, 2}, {2, 3, 8, 10}},
			[]uint16{0xca4, 0x4480, 0x1600, 0x214},
		},
		{
			"self-port-24",
			[]uint16{0xc618, 0x338d},
			[]Link{{1, 1, 9, 0}},
			[]uint16{0xc618, 0x2205},
		},
		{
			"chain-back-25",
			[]uint16{0x9b93, 0x27dd, 0x691c, 0x3db6, 0x3a27},
			[]Link{{3, 4, 7, 15}, {2, 3, 11, 12}, {1, 2, 15, 15}, {0, 1, 6, 9}},
			[]uint16{0x9b93, 0x27dd, 0x691c, 0x3db2, 0x3a27},
		},
		{
			"split-family-26",
			[]uint16{0xe368, 0x58, 0x7051, 0x230e, 0xb254, 0xf647},
			[]Link{{0, 1, 10, 14}, {2, 3, 12, 1}, {3, 4, 9, 3}},
			[]uint16{0x2320, 0x58, 0x7051, 0x230e, 0xb254, 0xf647},
		},
		{
			"two-labels-27",
			[]uint16{0x4d3b, 0xb24b, 0xdce9},
			[]Link{{0, 1, 15, 1}, {0, 1, 3, 9}, {1, 2, 0, 11}},
			[]uint16{0x4d3b, 0xb24b, 0xdce9},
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
