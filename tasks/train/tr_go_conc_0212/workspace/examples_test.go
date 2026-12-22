package chimerun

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
			Query{50, 18, 50, 4, 0},
			0, []int{1},
		},
		{
			Query{19, 5, 41, 2, 1},
			2, []int{1},
		},
		{
			Query{17, 11, 54, 4, 2},
			2, []int{1},
		},
		{
			Query{49, 8, 39, 0, 3},
			-1, []int{},
		},
		{
			Query{20, 4, 59, 4, 0},
			-1, []int{},
		},
		{
			Query{6, 35, 43, 5, 1},
			4, []int{5},
		},
		{
			Query{58, 41, 34, 8, 2},
			5, []int{1},
		},
		{
			Query{20, 33, 5, 1, 3},
			-1, []int{},
		},
		{
			Query{27, 7, 5, 1, 0},
			-1, []int{},
		},
		{
			Query{32, 31, 62, 3, 1},
			-1, []int{},
		},
		{
			Query{47, 24, 34, 3, 2},
			-1, []int{},
		},
		{
			Query{28, 28, 17, 4, 3},
			1, []int{1},
		},
		{
			Query{31, 46, 4, 3, 0},
			-1, []int{},
		},
		{
			Query{34, 22, 34, 2, 1},
			0, []int{1},
		},
		{
			Query{39, 61, 59, 6, 2},
			2, []int{1},
		},
		{
			Query{8, 53, 20, 1, 3},
			-1, []int{},
		},
		{
			Query{51, 30, 55, 1, 0},
			-1, []int{},
		},
		{
			Query{13, 37, 40, 6, 1},
			4, []int{4},
		},
		{
			Query{25, 63, 11, 5, 2},
			4, []int{4},
		},
		{
			Query{60, 0, 5, 0, 3},
			-1, []int{},
		},
		{
			Query{0, 0, 50, 5, 0},
			-1, []int{},
		},
		{
			Query{13, 43, 26, 2, 1},
			-1, []int{},
		},
		{
			Query{25, 25, 20, 2, 2},
			-1, []int{},
		},
		{
			Query{8, 48, 27, 0, 3},
			-1, []int{},
		},
		{
			Query{28, 45, 63, 0, 0},
			-1, []int{},
		},
		{
			Query{40, 30, 57, 6, 1},
			3, []int{1},
		},
		{
			Query{62, 35, 62, 8, 2},
			0, []int{1},
		},
		{
			Query{40, 57, 60, 4, 3},
			3, []int{1},
		},
		{
			Query{43, 10, 5, 8, 0},
			-1, []int{},
		},
		{
			Query{17, 14, 55, 6, 1},
			4, []int{2},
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
		{47, 0, [4]int{-1, -1, -1, 62}},
		{11, 1, [4]int{-1, -1, 14, 60}},
		{9, 2, [4]int{10, 10, 12, 4}},
		{9, 3, [4]int{10, 10, 12, 20}},
		{28, 0, [4]int{29, 17, -1, 49}},
		{12, 1, [4]int{13, 13, -1, 0}},
		{31, 2, [4]int{-1, -1, -1, 29}},
		{21, 3, [4]int{22, 26, 24, 5}},
		{43, 0, [4]int{-1, -1, 46, 46}},
		{27, 1, [4]int{-1, -1, 30, 61}},
		{18, 2, [4]int{19, 23, 21, 41}},
		{34, 3, [4]int{35, 43, 37, 58}},
		{9, 0, [4]int{10, 10, 12, 36}},
		{55, 1, [4]int{-1, -1, 58, 47}},
		{33, 2, [4]int{34, 42, 36, 38}},
		{40, 3, [4]int{41, 33, -1, 18}},
		{41, 0, [4]int{42, 34, 44, 38}},
		{33, 1, [4]int{34, 42, 36, 22}},
		{58, 2, [4]int{59, 55, 61, 11}},
		{55, 3, [4]int{-1, -1, 58, 15}},
		{42, 0, [4]int{43, 35, 45, 42}},
		{28, 1, [4]int{29, 17, -1, 1}},
		{59, 2, [4]int{-1, -1, 62, 15}},
		{7, 3, [4]int{-1, -1, 10, 12}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
