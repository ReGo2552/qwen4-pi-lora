package duetalign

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
			Query{30, 33, 30, 3, 0},
			1, []int{18},
		},
		{
			Query{18, 1, 36, 0, 1},
			-1, []int{},
		},
		{
			Query{35, 30, 27, 8, 2},
			2, []int{33},
		},
		{
			Query{37, 36, 12, 6, 3},
			2, []int{2, 20},
		},
		{
			Query{57, 17, 6, 4, 0},
			1, []int{21},
		},
		{
			Query{53, 47, 28, 5, 1},
			2, []int{27},
		},
		{
			Query{40, 1, 20, 1, 2},
			-1, []int{},
		},
		{
			Query{47, 22, 2, 5, 3},
			2, []int{26, 30},
		},
		{
			Query{22, 36, 36, 5, 0},
			2, []int{2, 6, 20},
		},
		{
			Query{48, 54, 10, 0, 1},
			-1, []int{},
		},
		{
			Query{28, 27, 1, 7, 2},
			3, []int{1, 5, 9, 16, 20},
		},
		{
			Query{9, 9, 20, 7, 3},
			0, []int{9},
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
		{15, 0, [4]int{13, 3, -1, 11}},
		{3, 1, [4]int{1, 7, 48, -1}},
		{62, 2, [4]int{60, 50, 47, 26}},
		{22, 3, [4]int{20, 26, 37, 2}},
		{58, 0, [4]int{56, 62, 43, 22}},
		{42, 1, [4]int{40, 46, 42, 22}},
		{42, 2, [4]int{40, 46, -1, 22}},
		{5, 3, [4]int{5, 9, 20, 1}},
		{63, 0, [4]int{61, 51, 63, 27}},
		{58, 1, [4]int{56, 62, 43, 22}},
		{36, 2, [4]int{36, 40, -1, 16}},
		{11, 3, [4]int{9, 15, 56, 7}},
		{21, 0, [4]int{21, 25, 21, 1}},
		{50, 1, [4]int{48, 54, 35, -1}},
		{27, 2, [4]int{25, 31, 57, 7}},
		{31, 3, [4]int{29, 19, 61, 11}},
		{63, 0, [4]int{61, 51, 63, 27}},
		{63, 1, [4]int{61, 51, 63, 27}},
		{49, 2, [4]int{49, 53, 19, -1}},
		{41, 3, [4]int{41, 45, 26, 21}},
		{14, 0, [4]int{12, 2, -1, 10}},
		{53, 1, [4]int{53, 57, 23, 17}},
		{10, 2, [4]int{8, 14, 40, 6}},
		{51, 3, [4]int{49, 55, -1, -1}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
