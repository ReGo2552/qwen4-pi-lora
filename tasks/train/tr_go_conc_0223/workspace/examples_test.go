package bevelreturn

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
			Query{42, 55, 42, 3, 0},
			-1, []int{},
		},
		{
			Query{15, 0, 60, 0, 1},
			-1, []int{},
		},
		{
			Query{14, 11, 45, 5, 2},
			4, []int{0, 2, 3},
		},
		{
			Query{35, 50, 46, 1, 3},
			-1, []int{},
		},
		{
			Query{23, 50, 54, 0, 0},
			-1, []int{},
		},
		{
			Query{35, 33, 15, 1, 1},
			-1, []int{},
		},
		{
			Query{46, 48, 12, 5, 2},
			4, []int{0, 2, 3},
		},
		{
			Query{49, 19, 43, 4, 3},
			4, []int{0},
		},
		{
			Query{34, 63, 1, 7, 0},
			4, []int{0},
		},
		{
			Query{24, 1, 4, 3, 1},
			-1, []int{},
		},
		{
			Query{9, 20, 62, 8, 2},
			4, []int{0, 3},
		},
		{
			Query{56, 56, 40, 2, 3},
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
		{19, 0, [4]int{20, 44, -1, 2}},
		{34, 1, [4]int{39, 56, -1, 17}},
		{35, 2, [4]int{36, 60, -1, 18}},
		{52, 3, [4]int{57, -1, -1, 39}},
		{23, 0, [4]int{24, 45, -1, 6}},
		{32, 1, [4]int{37, 48, -1, 19}},
		{1, 2, [4]int{6, 20, -1, -1}},
		{18, 3, [4]int{23, 40, -1, 1}},
		{19, 0, [4]int{20, 44, -1, 2}},
		{12, 1, [4]int{1, 19, -1, -1}},
		{42, 2, [4]int{47, 58, 38, 25}},
		{49, 3, [4]int{54, -1, -1, 32}},
		{1, 0, [4]int{6, 20, -1, -1}},
		{29, 1, [4]int{18, 39, 25, 12}},
		{19, 2, [4]int{20, 44, -1, 2}},
		{20, 3, [4]int{25, 33, -1, 7}},
		{44, 0, [4]int{33, 51, 40, 31}},
		{20, 1, [4]int{25, 33, -1, 7}},
		{60, 2, [4]int{49, -1, -1, 47}},
		{61, 3, [4]int{50, -1, -1, 44}},
		{15, 0, [4]int{0, 31, -1, -1}},
		{53, 1, [4]int{58, -1, 49, 36}},
		{4, 2, [4]int{9, 17, -1, -1}},
		{35, 3, [4]int{36, 60, 47, 18}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
