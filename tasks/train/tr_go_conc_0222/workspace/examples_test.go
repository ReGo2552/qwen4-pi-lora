package loupeindex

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
			Query{13, 1, 13, 4, 0},
			-1, []int{},
		},
		{
			Query{61, 28, 57, 7, 1},
			6, []int{1, 5},
		},
		{
			Query{9, 2, 13, 6, 2},
			6, []int{2, 4},
		},
		{
			Query{9, 62, 26, 5, 3},
			-1, []int{},
		},
		{
			Query{31, 43, 56, 7, 0},
			-1, []int{},
		},
		{
			Query{25, 29, 51, 4, 1},
			-1, []int{},
		},
		{
			Query{3, 37, 11, 8, 2},
			6, []int{3, 3},
		},
		{
			Query{41, 16, 22, 2, 3},
			-1, []int{},
		},
		{
			Query{23, 47, 25, 2, 0},
			-1, []int{},
		},
		{
			Query{25, 47, 10, 1, 1},
			-1, []int{},
		},
		{
			Query{25, 42, 2, 4, 2},
			-1, []int{},
		},
		{
			Query{32, 32, 51, 5, 3},
			4, []int{0, 4},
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
		{36, 0, [4]int{41, 40, 6, 20}},
		{57, 1, [4]int{54, 61, 24, 41}},
		{52, 2, [4]int{57, 56, 5, 36}},
		{62, 3, [4]int{51, -1, 46, 46}},
		{7, 0, [4]int{-1, 11, 52, -1}},
		{38, 1, [4]int{43, 42, 39, 22}},
		{38, 2, [4]int{43, 42, 36, 22}},
		{39, 3, [4]int{-1, 43, 53, 23}},
		{49, 0, [4]int{62, 53, 19, 33}},
		{22, 1, [4]int{27, 26, 38, 6}},
		{61, 2, [4]int{50, -1, 29, 45}},
		{52, 3, [4]int{57, 56, 6, 36}},
		{44, 0, [4]int{33, -1, 14, 28}},
		{40, 1, [4]int{37, 44, 11, 24}},
		{13, 2, [4]int{2, -1, 30, -1}},
		{18, 3, [4]int{31, 22, 32, 2}},
		{14, 0, [4]int{3, -1, 44, -1}},
		{3, 1, [4]int{-1, 7, 49, -1}},
		{57, 2, [4]int{54, 61, 25, 41}},
		{28, 3, [4]int{17, -1, 12, 12}},
		{25, 0, [4]int{22, 29, 25, 9}},
		{30, 1, [4]int{19, -1, 46, 14}},
		{24, 2, [4]int{21, 28, 11, 8}},
		{22, 3, [4]int{27, 26, 36, 6}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
