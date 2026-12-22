package burnishturn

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
			Query{43, 58, 43, 1, 0},
			-1, []int{},
		},
		{
			Query{43, 36, 30, 0, 1},
			-1, []int{},
		},
		{
			Query{7, 56, 46, 2, 2},
			-1, []int{},
		},
		{
			Query{19, 16, 5, 4, 3},
			2, []int{3},
		},
		{
			Query{42, 50, 40, 8, 0},
			-1, []int{},
		},
		{
			Query{9, 12, 47, 5, 1},
			4, []int{1},
		},
		{
			Query{47, 14, 14, 0, 2},
			-1, []int{},
		},
		{
			Query{15, 39, 53, 0, 3},
			-1, []int{},
		},
		{
			Query{14, 5, 45, 5, 0},
			2, []int{0},
		},
		{
			Query{53, 11, 5, 1, 1},
			-1, []int{},
		},
		{
			Query{57, 47, 31, 2, 2},
			-1, []int{},
		},
		{
			Query{15, 15, 63, 7, 3},
			2, []int{3},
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
		{2, 0, [4]int{3, 22, 2, 32}},
		{1, 1, [4]int{2, 21, -1, 16}},
		{28, 2, [4]int{29, -1, -1, 13}},
		{13, 3, [4]int{14, -1, -1, 28}},
		{37, 0, [4]int{38, 57, -1, 22}},
		{1, 1, [4]int{2, 21, -1, 16}},
		{59, 2, [4]int{-1, 15, -1, 59}},
		{23, 3, [4]int{-1, 43, -1, 53}},
		{23, 0, [4]int{-1, 43, -1, 53}},
		{23, 1, [4]int{-1, 43, 20, 53}},
		{11, 2, [4]int{-1, 31, -1, 56}},
		{34, 3, [4]int{35, 54, -1, 34}},
		{54, 0, [4]int{55, 10, -1, 39}},
		{50, 1, [4]int{51, 6, -1, 35}},
		{42, 2, [4]int{43, 62, 40, 42}},
		{28, 3, [4]int{29, -1, -1, 13}},
		{52, 0, [4]int{53, 8, -1, 7}},
		{31, 1, [4]int{-1, -1, 30, 61}},
		{30, 2, [4]int{31, -1, -1, 45}},
		{54, 3, [4]int{55, 10, 55, 39}},
		{23, 0, [4]int{-1, 43, -1, 53}},
		{26, 1, [4]int{27, 46, 24, 41}},
		{17, 2, [4]int{18, 37, -1, 17}},
		{2, 3, [4]int{3, 22, -1, 32}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
