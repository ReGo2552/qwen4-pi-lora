package unisonboxes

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
			Query{29, 29, 29, 4, 0},
			0, []int{29},
		},
		{
			Query{62, 27, 32, 3, 1},
			-1, []int{},
		},
		{
			Query{20, 50, 46, 6, 2},
			5, []int{0, 1, 2, 8},
		},
		{
			Query{24, 3, 9, 3, 3},
			-1, []int{},
		},
		{
			Query{7, 39, 38, 0, 0},
			-1, []int{},
		},
		{
			Query{40, 9, 1, 2, 1},
			-1, []int{},
		},
		{
			Query{29, 48, 57, 1, 2},
			-1, []int{},
		},
		{
			Query{21, 23, 3, 1, 3},
			-1, []int{},
		},
		{
			Query{0, 8, 50, 5, 0},
			3, []int{0},
		},
		{
			Query{62, 61, 35, 6, 1},
			2, []int{60},
		},
		{
			Query{20, 48, 30, 4, 2},
			3, []int{0},
		},
		{
			Query{50, 50, 20, 7, 3},
			0, []int{50},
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
		{10, 0, [4]int{9, 6, -1, 10}},
		{7, 1, [4]int{5, 7, 19, 13}},
		{28, 2, [4]int{28, 16, 52, 3}},
		{35, 3, [4]int{33, 35, 11, 28}},
		{14, 0, [4]int{13, 10, -1, 11}},
		{39, 1, [4]int{37, 39, 27, 29}},
		{31, 2, [4]int{29, 31, 55, 15}},
		{29, 3, [4]int{28, 21, 53, 7}},
		{28, 0, [4]int{28, 16, 52, 3}},
		{22, 1, [4]int{21, 18, -1, 9}},
		{50, 2, [4]int{49, 62, 14, 24}},
		{0, 3, [4]int{0, 4, 0, 0}},
		{19, 0, [4]int{17, 19, 7, 12}},
		{39, 1, [4]int{37, 39, 27, 29}},
		{16, 2, [4]int{16, 20, 4, 0}},
		{33, 3, [4]int{32, 41, 9, 20}},
		{44, 0, [4]int{44, 32, 56, 19}},
		{41, 1, [4]int{40, 33, 41, 22}},
		{33, 2, [4]int{32, 41, -1, 20}},
		{35, 3, [4]int{33, 35, 11, 28}},
		{26, 0, [4]int{25, 22, 38, 10}},
		{29, 1, [4]int{28, 21, -1, 7}},
		{39, 2, [4]int{37, 39, -1, 29}},
		{54, 3, [4]int{53, 50, -1, 25}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
