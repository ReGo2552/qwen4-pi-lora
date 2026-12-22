package reedstamp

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
			[]uint16{0xc8ca, 0x911e},
			[]Link{{0, 1, 1, 10}},
			[]uint16{0xc8, 0x1a},
		},
		{
			"fork-1",
			[]uint16{0x1dc5, 0xc8ca, 0x26b5, 0xfe6a},
			[]Link{{0, 1, 12, 5}, {0, 2, 9, 4}, {0, 3, 2, 15}},
			[]uint16{0xc01, 0x42, 0x210, 0x1800},
		},
		{
			"directed-cycle-2",
			[]uint16{0xb0fc, 0x4dc1, 0x2ffa, 0xb24b},
			[]Link{{0, 1, 4, 10}, {1, 2, 15, 7}, {2, 0, 6, 15}, {2, 3, 6, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-3",
			[]uint16{0x1ec9, 0x7ecb},
			[]Link{{1, 1, 12, 12}},
			[]uint16{0x1ec9, 0x1},
		},
		{
			"chain-back-4",
			[]uint16{0x5666, 0xf50a, 0x4280, 0x6388, 0xd297},
			[]Link{{3, 4, 11, 12}, {2, 3, 7, 7}, {1, 2, 14, 4}, {0, 1, 10, 7}},
			[]uint16{0x4022, 0x1008, 0x80, 0x2000, 0x4000},
		},
		{
			"split-family-5",
			[]uint16{0x573e, 0xb145, 0xcbbc, 0x770e, 0x2a66, 0xca37},
			[]Link{{0, 1, 5, 0}, {2, 3, 9, 2}, {3, 4, 2, 13}},
			[]uint16{0x20, 0x1000, 0x0, 0x0, 0x0, 0xca37},
		},
		{
			"two-labels-6",
			[]uint16{0xb919, 0xb755, 0x32a8},
			[]Link{{0, 1, 15, 3}, {0, 1, 3, 7}, {1, 2, 8, 15}},
			[]uint16{0x1818, 0x401, 0x8},
		},
		{
			"one-link-7",
			[]uint16{0x81f3, 0x5ffe},
			[]Link{{0, 1, 3, 12}},
			[]uint16{0x81f3, 0x5252},
		},
		{
			"fork-8",
			[]uint16{0xc499, 0xadb7, 0xa639, 0x6589},
			[]Link{{0, 1, 7, 12}, {0, 2, 4, 4}, {0, 3, 3, 8}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"directed-cycle-9",
			[]uint16{0x8b4b, 0xc715, 0x4e76, 0xb80d},
			[]Link{{0, 1, 1, 7}, {1, 2, 7, 14}, {2, 0, 13, 10}, {2, 3, 6, 0}},
			[]uint16{0x800, 0x100, 0x10, 0x2000},
		},
		{
			"self-port-10",
			[]uint16{0xc8d7, 0x0},
			[]Link{{1, 1, 3, 0}},
			[]uint16{0xc8d7, 0x0},
		},
		{
			"chain-back-11",
			[]uint16{0x5d64, 0x91ee, 0x67cd, 0x8643, 0x86f8},
			[]Link{{3, 4, 10, 13}, {2, 3, 4, 15}, {1, 2, 14, 7}, {0, 1, 15, 14}},
			[]uint16{0x0, 0x0, 0x0, 0x0, 0x0},
		},
		{
			"split-family-12",
			[]uint16{0x3a5a, 0x4c6e, 0xda55, 0x1d58, 0x9307, 0x3f17},
			[]Link{{0, 1, 15, 12}, {2, 3, 9, 13}, {3, 4, 14, 9}},
			[]uint16{0x381a, 0x4802, 0x4810, 0x400, 0x200, 0x3f17},
		},
		{
			"two-labels-13",
			[]uint16{0x127b, 0x373f, 0x188d},
			[]Link{{0, 1, 12, 14}, {0, 1, 0, 10}, {1, 2, 12, 12}},
			[]uint16{0x1028, 0x2400, 0x5},
		},
		{
			"one-link-14",
			[]uint16{0xeaf4, 0xebb},
			[]Link{{0, 1, 2, 15}},
			[]uint16{0xa2e4, 0x21a},
		},
		{
			"fork-15",
			[]uint16{0xb98, 0x2ef2, 0x1bab, 0xc7fa},
			[]Link{{0, 1, 0, 9}, {0, 2, 7, 7}, {0, 3, 13, 12}},
			[]uint16{0x910, 0x840, 0x21, 0x4200},
		},
		{
			"directed-cycle-16",
			[]uint16{0xcd93, 0x92c0, 0x2031, 0x9031},
			[]Link{{0, 1, 5, 7}, {1, 2, 5, 11}, {2, 0, 12, 2}, {2, 3, 5, 3}},
			[]uint16{0x400, 0x80, 0x20, 0x8000},
		},
		{
			"self-port-17",
			[]uint16{0x3fda, 0x31c1},
			[]Link{{1, 1, 8, 10}},
			[]uint16{0x3fda, 0x100},
		},
		{
			"chain-back-18",
			[]uint16{0x11c6, 0xdc0a, 0xaffd, 0xb410, 0xe7d4},
			[]Link{{3, 4, 13, 5}, {2, 3, 5, 6}, {1, 2, 5, 1}, {0, 1, 5, 13}},
			[]uint16{0x104, 0x8000, 0x2000, 0x10, 0x400},
		},
		{
			"split-family-19",
			[]uint16{0x1d07, 0xe7d4, 0x37f8, 0xdb9d, 0xc512, 0xf6dc},
			[]Link{{0, 1, 4, 0}, {2, 3, 1, 4}, {3, 4, 14, 9}},
			[]uint16{0x1104, 0x8400, 0x1528, 0x5018, 0x4010, 0xf6dc},
		},
		{
			"two-labels-20",
			[]uint16{0x1ec6, 0xd108, 0x8237},
			[]Link{{0, 1, 3, 7}, {0, 1, 15, 12}, {1, 2, 3, 1}},
			[]uint16{0x0, 0x0, 0x0},
		},
		{
			"one-link-21",
			[]uint16{0x798b, 0x0},
			[]Link{{0, 1, 13, 7}},
			[]uint16{0x0, 0x0},
		},
		{
			"fork-22",
			[]uint16{0x659e, 0x6d41, 0x88d2, 0x5691},
			[]Link{{0, 1, 3, 7}, {0, 2, 7, 13}, {0, 3, 2, 4}},
			[]uint16{0x2080, 0x2000, 0x8000, 0x400},
		},
		{
			"directed-cycle-23",
			[]uint16{0xab4, 0x5005, 0xae09, 0xef57},
			[]Link{{0, 1, 3, 0}, {1, 2, 5, 8}, {2, 0, 4, 2}, {2, 3, 9, 7}},
			[]uint16{0x0, 0x0, 0x0, 0x0},
		},
		{
			"self-port-24",
			[]uint16{0x536e, 0x3cd9},
			[]Link{{1, 1, 10, 14}},
			[]uint16{0x536e, 0x400},
		},
		{
			"chain-back-25",
			[]uint16{0x962d, 0xec, 0x2725, 0xcb69, 0xbb3c},
			[]Link{{3, 4, 9, 1}, {2, 3, 2, 0}, {1, 2, 0, 13}, {0, 1, 10, 2}},
			[]uint16{0x1008, 0x20, 0x200, 0x20, 0x2000},
		},
		{
			"split-family-26",
			[]uint16{0x1108, 0xfd36, 0x4bda, 0xf249, 0xa4bc, 0xae3b},
			[]Link{{0, 1, 11, 9}, {2, 3, 11, 10}, {3, 4, 15, 8}},
			[]uint16{0x1008, 0x100, 0x0, 0x0, 0x0, 0xae3b},
		},
		{
			"two-labels-27",
			[]uint16{0x2455, 0xfacd, 0x81e0},
			[]Link{{0, 1, 14, 5}, {0, 1, 6, 9}, {1, 2, 15, 9}},
			[]uint16{0x4, 0x8, 0x100},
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
