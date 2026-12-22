package foldframe

import (
	"context"
	"slices"
	"testing"
)

func TestBenchQueries(t *testing.T) {
	set := []struct {
		q      Query
		depth  int
		values []int
	}{
		{
			Query{31, 49, 31, 7, 0},
			-1, []int{},
		},
		{
			Query{29, 45, 17, 1, 1},
			-1, []int{},
		},
		{
			Query{34, 10, 32, 2, 2},
			-1, []int{},
		},
		{
			Query{53, 63, 31, 1, 3},
			1, []int{56},
		},
		{
			Query{44, 13, 34, 0, 0},
			-1, []int{},
		},
		{
			Query{21, 52, 24, 6, 1},
			3, []int{16},
		},
		{
			Query{50, 36, 37, 0, 2},
			-1, []int{},
		},
		{
			Query{27, 25, 5, 7, 3},
			5, []int{52, 56, 60},
		},
		{
			Query{8, 48, 50, 2, 0},
			-1, []int{},
		},
		{
			Query{9, 3, 48, 0, 1},
			-1, []int{},
		},
		{
			Query{28, 23, 28, 6, 2},
			5, []int{32},
		},
		{
			Query{31, 31, 60, 6, 3},
			5, []int{52, 56, 60},
		},
	}
	for _, row := range set {
		for _, n := range []int{1, 4} {
			ans, e := Inspect(context.Background(), row.q, n, nil)
			if e != nil || ans.Depth != row.depth || !slices.Equal(ans.Values, row.values) {
				t.Fatalf("query=%+v lanes=%d got=%+v err=%v expected depth=%d values=%v", row.q, n, ans, e, row.depth, row.values)
			}
		}
	}
}
func TestBenchTransitionPlates(t *testing.T) {
	for _, r := range []struct {
		id, dial int
		ends     [4]int
	}{
		{28, 0, [4]int{-1, 40, 12, -1}},
		{3, 1, [4]int{6, -1, -1, 2}},
		{45, 2, [4]int{-1, 57, -1, -1}},
		{22, 3, [4]int{25, 34, -1, 21}},
		{1, 0, [4]int{4, -1, -1, 0}},
		{37, 1, [4]int{40, 49, 21, -1}},
		{48, 2, [4]int{-1, -1, 32, -1}},
		{2, 3, [4]int{5, -1, -1, 1}},
		{25, 0, [4]int{28, 37, 9, -1}},
		{2, 1, [4]int{5, -1, -1, 1}},
		{53, 2, [4]int{56, -1, 37, -1}},
		{25, 3, [4]int{28, 37, -1, -1}},
		{22, 0, [4]int{25, 34, 6, 21}},
		{47, 1, [4]int{-1, 59, 31, -1}},
		{63, 2, [4]int{-1, -1, 47, 62}},
		{58, 3, [4]int{61, -1, -1, -1}},
		{59, 0, [4]int{62, -1, 43, -1}},
		{31, 1, [4]int{-1, 43, -1, -1}},
		{11, 2, [4]int{14, 23, -1, -1}},
		{28, 3, [4]int{-1, 40, -1, -1}},
		{29, 0, [4]int{-1, 41, 13, -1}},
		{42, 1, [4]int{45, 54, 26, 41}},
		{62, 2, [4]int{-1, -1, 46, 61}},
		{6, 3, [4]int{9, 18, -1, -1}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
