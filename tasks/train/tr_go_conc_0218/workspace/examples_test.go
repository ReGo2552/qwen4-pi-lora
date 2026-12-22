package shutterquart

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
			Query{38, 29, 38, 5, 0},
			0, []int{38},
		},
		{
			Query{6, 44, 23, 3, 1},
			-1, []int{},
		},
		{
			Query{42, 31, 30, 7, 2},
			6, []int{30},
		},
		{
			Query{59, 24, 31, 7, 3},
			-1, []int{},
		},
		{
			Query{63, 18, 17, 2, 0},
			-1, []int{},
		},
		{
			Query{16, 59, 32, 7, 1},
			-1, []int{},
		},
		{
			Query{35, 58, 37, 2, 2},
			-1, []int{},
		},
		{
			Query{4, 16, 34, 0, 3},
			-1, []int{},
		},
		{
			Query{19, 24, 24, 8, 0},
			8, []int{24},
		},
		{
			Query{55, 63, 7, 6, 1},
			4, []int{7},
		},
		{
			Query{23, 4, 23, 2, 2},
			0, []int{23},
		},
		{
			Query{46, 46, 20, 6, 3},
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
		{22, 0, [4]int{23, 41, 20, 18}},
		{7, 1, [4]int{7, 56, 21, -1}},
		{62, 2, [4]int{-1, -1, 28, 58}},
		{8, 3, [4]int{9, 12, 58, -1}},
		{58, 0, [4]int{-1, 47, 56, -1}},
		{46, 1, [4]int{-1, -1, 60, -1}},
		{32, 2, [4]int{33, 6, 2, -1}},
		{47, 3, [4]int{-1, -1, 29, -1}},
		{39, 0, [4]int{-1, 58, 37, -1}},
		{59, 1, [4]int{-1, 63, 9, -1}},
		{3, 2, [4]int{3, 52, 33, 15}},
		{10, 3, [4]int{11, 44, 56, -1}},
		{38, 0, [4]int{-1, 42, 36, -1}},
		{21, 1, [4]int{22, 25, 39, 17}},
		{38, 2, [4]int{-1, 42, 4, -1}},
		{60, 3, [4]int{61, -1, 46, 56}},
		{49, 0, [4]int{-1, 23, 51, -1}},
		{63, 1, [4]int{-1, -1, 13, 59}},
		{20, 2, [4]int{21, 9, 54, 16}},
		{38, 3, [4]int{-1, 42, 20, -1}},
		{17, 0, [4]int{18, 21, 19, -1}},
		{0, 1, [4]int{1, 4, 18, 12}},
		{38, 2, [4]int{-1, 42, 4, -1}},
		{55, 3, [4]int{-1, 59, 37, -1}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
