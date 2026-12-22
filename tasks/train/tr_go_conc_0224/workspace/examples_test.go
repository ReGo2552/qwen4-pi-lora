package reticlecost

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
			Query{8, 12, 8, 1, 0},
			0, []int{0},
		},
		{
			Query{54, 16, 32, 5, 1},
			5, []int{3},
		},
		{
			Query{31, 13, 16, 6, 2},
			3, []int{3},
		},
		{
			Query{45, 24, 53, 4, 3},
			4, []int{3},
		},
		{
			Query{48, 50, 36, 1, 0},
			-1, []int{},
		},
		{
			Query{21, 53, 37, 8, 1},
			5, []int{3},
		},
		{
			Query{11, 25, 58, 0, 2},
			-1, []int{},
		},
		{
			Query{35, 11, 23, 8, 3},
			5, []int{2},
		},
		{
			Query{56, 63, 8, 7, 0},
			5, []int{2},
		},
		{
			Query{47, 3, 50, 3, 1},
			-1, []int{},
		},
		{
			Query{48, 3, 29, 5, 2},
			5, []int{2},
		},
		{
			Query{62, 62, 13, 4, 3},
			-1, []int{},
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
		{12, 0, [4]int{3, -1, 29, -1}},
		{53, 1, [4]int{-1, 57, 10, 36}},
		{20, 2, [4]int{17, 24, 45, 2}},
		{25, 3, [4]int{22, 29, 38, 7}},
		{32, 0, [4]int{-1, 36, 49, 18}},
		{32, 1, [4]int{-1, 36, 53, 18}},
		{47, 2, [4]int{-1, -1, 52, 29}},
		{4, 3, [4]int{1, 8, 17, -1}},
		{16, 0, [4]int{-1, 20, 33, 1}},
		{21, 1, [4]int{-1, 25, 42, 6}},
		{42, 2, [4]int{-1, 46, 51, 24}},
		{12, 3, [4]int{3, -1, 25, -1}},
		{38, 0, [4]int{41, 42, 55, 27}},
		{55, 1, [4]int{61, 59, 8, 44}},
		{37, 2, [4]int{-1, 41, 62, 23}},
		{58, 3, [4]int{-1, 62, 7, 41}},
		{37, 0, [4]int{-1, 41, 54, 23}},
		{53, 1, [4]int{-1, 57, 10, 36}},
		{59, 2, [4]int{62, 63, 0, 45}},
		{9, 3, [4]int{6, 13, 22, -1}},
		{59, 0, [4]int{62, 63, 8, 45}},
		{38, 1, [4]int{41, 42, 59, 27}},
		{8, 2, [4]int{2, 12, 17, -1}},
		{1, 3, [4]int{4, 5, 30, -1}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
