package filmshoe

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
			Query{19, 13, 19, 4, 0},
			0, []int{},
		},
		{
			Query{53, 39, 55, 5, 1},
			2, []int{0, 0},
		},
		{
			Query{27, 43, 59, 7, 2},
			4, []int{2, 3, 3, 2},
		},
		{
			Query{25, 37, 13, 4, 3},
			-1, []int{},
		},
		{
			Query{40, 26, 57, 8, 0},
			2, []int{3, 0},
		},
		{
			Query{43, 15, 24, 4, 1},
			4, []int{1, 1, 2, 1},
		},
		{
			Query{48, 16, 6, 4, 2},
			-1, []int{},
		},
		{
			Query{32, 34, 9, 2, 3},
			-1, []int{},
		},
		{
			Query{14, 23, 39, 1, 0},
			-1, []int{},
		},
		{
			Query{26, 1, 28, 8, 1},
			6, []int{1, 3, 2, 1, 1, 2},
		},
		{
			Query{22, 52, 2, 8, 2},
			3, []int{3, 3, 1},
		},
		{
			Query{31, 31, 44, 0, 3},
			-1, []int{},
		},
		{
			Query{15, 4, 28, 0, 0},
			-1, []int{},
		},
		{
			Query{62, 43, 62, 6, 1},
			0, []int{},
		},
		{
			Query{3, 37, 22, 6, 2},
			4, []int{2, 0, 0, 3},
		},
		{
			Query{15, 20, 51, 0, 3},
			-1, []int{},
		},
		{
			Query{12, 35, 22, 0, 0},
			-1, []int{},
		},
		{
			Query{30, 55, 9, 2, 1},
			-1, []int{},
		},
		{
			Query{4, 33, 1, 1, 2},
			1, []int{2},
		},
		{
			Query{30, 50, 0, 5, 3},
			-1, []int{},
		},
		{
			Query{47, 34, 59, 4, 0},
			1, []int{1},
		},
		{
			Query{47, 18, 50, 3, 1},
			-1, []int{},
		},
		{
			Query{14, 14, 33, 1, 2},
			-1, []int{},
		},
		{
			Query{42, 0, 12, 5, 3},
			4, []int{0, 1, 1, 2},
		},
		{
			Query{23, 62, 33, 7, 0},
			2, []int{2, 3},
		},
		{
			Query{31, 14, 41, 0, 1},
			-1, []int{},
		},
		{
			Query{57, 9, 57, 1, 2},
			0, []int{},
		},
		{
			Query{16, 10, 12, 5, 3},
			-1, []int{},
		},
		{
			Query{29, 36, 18, 3, 0},
			-1, []int{},
		},
		{
			Query{31, 17, 0, 4, 1},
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
		{62, 0, [4]int{63, 10, 59, -1}},
		{40, 1, [4]int{41, 52, 34, 56}},
		{40, 2, [4]int{-1, 52, 34, 56}},
		{6, 3, [4]int{7, 18, 9, 30}},
		{8, 0, [4]int{-1, 20, 2, 24}},
		{3, 1, [4]int{-1, -1, 12, 31}},
		{22, 2, [4]int{23, 34, 25, 46}},
		{49, 3, [4]int{-1, -1, 52, -1}},
		{56, 0, [4]int{57, 4, 50, -1}},
		{39, 1, [4]int{-1, 51, 45, 51}},
		{45, 2, [4]int{-1, 57, 39, 49}},
		{28, 3, [4]int{29, 40, 19, 44}},
		{26, 0, [4]int{27, 38, -1, 34}},
		{23, 1, [4]int{-1, 35, 29, 35}},
		{37, 2, [4]int{-1, 49, -1, 57}},
		{62, 3, [4]int{-1, 10, 59, -1}},
		{47, 0, [4]int{-1, 59, -1, 59}},
		{28, 1, [4]int{-1, 40, 19, 44}},
		{62, 2, [4]int{63, 10, 59, -1}},
		{20, 3, [4]int{21, 32, 17, 36}},
		{42, 0, [4]int{43, 54, -1, 50}},
		{55, 1, [4]int{-1, 3, 61, -1}},
		{59, 2, [4]int{-1, 7, 62, -1}},
		{35, 3, [4]int{-1, -1, 44, 63}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
