package folioarms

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
			Query{5, 2, 5, 4, 0},
			0, []int{5},
		},
		{
			Query{5, 48, 15, 0, 1},
			-1, []int{},
		},
		{
			Query{23, 33, 15, 8, 2},
			7, []int{5, 10, 15, 21, 23, 26, 31, 37, 38, 42, 43, 47, 53, 58, 63},
		},
		{
			Query{58, 55, 19, 7, 3},
			7, []int{10, 15, 19, 26, 31, 34, 39, 42, 47, 54, 58, 59, 63},
		},
		{
			Query{52, 28, 52, 2, 0},
			0, []int{52},
		},
		{
			Query{34, 61, 2, 3, 1},
			3, []int{2, 34, 39, 49, 54},
		},
		{
			Query{27, 4, 3, 5, 2},
			5, []int{3, 6, 11, 19, 27, 34, 39, 42, 47, 55},
		},
		{
			Query{29, 53, 31, 4, 3},
			-1, []int{},
		},
		{
			Query{2, 55, 21, 5, 0},
			4, []int{2, 7, 16, 17, 21, 22, 32, 37},
		},
		{
			Query{1, 27, 47, 8, 1},
			8, []int{0, 1, 5, 6, 10, 11, 15, 16, 17, 18, 20, 21, 22, 23, 25, 26, 27, 30, 31, 32, 33, 36, 37, 38, 41, 42, 43, 46, 47, 48, 53, 58, 63},
		},
		{
			Query{44, 19, 40, 3, 2},
			-1, []int{},
		},
		{
			Query{63, 63, 32, 2, 3},
			-1, []int{},
		},
		{
			Query{20, 37, 12, 4, 0},
			-1, []int{},
		},
		{
			Query{43, 5, 43, 0, 1},
			0, []int{43},
		},
		{
			Query{11, 30, 10, 4, 2},
			2, []int{10, 11, 26},
		},
		{
			Query{7, 50, 7, 8, 3},
			0, []int{7},
		},
		{
			Query{53, 41, 63, 3, 0},
			2, []int{53, 58, 63},
		},
		{
			Query{19, 22, 26, 1, 1},
			-1, []int{},
		},
		{
			Query{21, 17, 62, 7, 2},
			-1, []int{},
		},
		{
			Query{27, 56, 34, 8, 3},
			5, []int{10, 26, 27, 34, 42, 54},
		},
		{
			Query{31, 33, 37, 2, 0},
			-1, []int{},
		},
		{
			Query{12, 52, 1, 3, 1},
			-1, []int{},
		},
		{
			Query{37, 37, 8, 5, 2},
			-1, []int{},
		},
		{
			Query{47, 47, 20, 4, 3},
			-1, []int{},
		},
		{
			Query{7, 6, 59, 3, 0},
			-1, []int{},
		},
		{
			Query{48, 47, 17, 4, 1},
			-1, []int{},
		},
		{
			Query{20, 59, 20, 1, 2},
			0, []int{20},
		},
		{
			Query{34, 2, 50, 1, 3},
			-1, []int{},
		},
		{
			Query{59, 37, 22, 4, 0},
			-1, []int{},
		},
		{
			Query{22, 36, 0, 6, 1},
			3, []int{0, 22, 37, 52},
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
		{21, 0, [4]int{26, 36, 17, 5}},
		{20, 1, [4]int{25, -1, 32, -1}},
		{8, 2, [4]int{13, -1, 36, -1}},
		{11, 3, [4]int{-1, 26, 55, -1}},
		{30, 0, [4]int{-1, 45, 26, -1}},
		{25, 1, [4]int{30, 40, 37, -1}},
		{51, 2, [4]int{-1, -1, -1, -1}},
		{27, 3, [4]int{-1, 42, 7, -1}},
		{60, 0, [4]int{-1, -1, 56, -1}},
		{20, 1, [4]int{25, -1, 32, -1}},
		{9, 2, [4]int{14, 24, 37, -1}},
		{27, 3, [4]int{-1, 42, 7, -1}},
		{63, 0, [4]int{-1, -1, 59, 47}},
		{22, 1, [4]int{27, 37, 34, -1}},
		{9, 2, [4]int{14, 24, 37, -1}},
		{42, 3, [4]int{47, 57, 22, 26}},
		{51, 0, [4]int{-1, -1, -1, -1}},
		{2, 1, [4]int{7, 17, -1, -1}},
		{46, 2, [4]int{-1, 61, 10, -1}},
		{19, 3, [4]int{-1, 34, -1, -1}},
		{48, 0, [4]int{53, -1, -1, 32}},
		{6, 1, [4]int{11, 21, 18, -1}},
		{40, 2, [4]int{45, -1, 4, -1}},
		{42, 3, [4]int{47, 57, 22, 26}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
