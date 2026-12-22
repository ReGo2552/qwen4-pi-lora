package counterdrum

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
			Query{36, 20, 36, 4, 0},
			0, []int{0, 0, 0, 0},
		},
		{
			Query{15, 43, 5, 4, 1},
			-1, []int{},
		},
		{
			Query{54, 27, 11, 1, 2},
			-1, []int{},
		},
		{
			Query{36, 10, 6, 8, 3},
			8, []int{-1, 8, -1, -1},
		},
		{
			Query{45, 9, 32, 5, 0},
			3, []int{-1, -1, 3, 3},
		},
		{
			Query{37, 55, 33, 5, 1},
			2, []int{2, 2, -1, -1},
		},
		{
			Query{50, 58, 33, 4, 2},
			4, []int{-1, -1, 4, -1},
		},
		{
			Query{7, 52, 0, 5, 3},
			-1, []int{},
		},
		{
			Query{62, 17, 4, 5, 0},
			5, []int{-1, -1, 5, -1},
		},
		{
			Query{52, 60, 46, 7, 1},
			-1, []int{},
		},
		{
			Query{48, 36, 58, 3, 2},
			-1, []int{},
		},
		{
			Query{37, 37, 20, 1, 3},
			-1, []int{},
		},
		{
			Query{50, 15, 62, 8, 0},
			-1, []int{},
		},
		{
			Query{63, 28, 63, 6, 1},
			0, []int{0, 0, 0, 0},
		},
		{
			Query{25, 18, 27, 1, 2},
			-1, []int{},
		},
		{
			Query{40, 19, 42, 0, 3},
			-1, []int{},
		},
		{
			Query{1, 55, 10, 7, 0},
			5, []int{-1, 5, -1, -1},
		},
		{
			Query{59, 7, 60, 4, 1},
			1, []int{1, -1, 1, 1},
		},
		{
			Query{44, 41, 49, 6, 2},
			-1, []int{},
		},
		{
			Query{54, 51, 26, 5, 3},
			4, []int{4, 4, -1, -1},
		},
		{
			Query{38, 1, 38, 8, 0},
			0, []int{0, 0, 0, 0},
		},
		{
			Query{56, 48, 34, 8, 1},
			5, []int{-1, 5, -1, -1},
		},
		{
			Query{31, 31, 44, 3, 2},
			-1, []int{},
		},
		{
			Query{49, 29, 44, 4, 3},
			-1, []int{},
		},
		{
			Query{56, 61, 35, 4, 0},
			-1, []int{},
		},
		{
			Query{47, 37, 4, 2, 1},
			-1, []int{},
		},
		{
			Query{10, 63, 10, 6, 2},
			0, []int{0, 0, 0, 0},
		},
		{
			Query{19, 11, 34, 5, 3},
			-1, []int{},
		},
		{
			Query{22, 49, 57, 3, 0},
			-1, []int{},
		},
		{
			Query{35, 45, 6, 2, 1},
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
		{36, 0, [4]int{37, -1, -1, 16}},
		{40, 1, [4]int{41, -1, -1, 20}},
		{22, 2, [4]int{23, -1, -1, 2}},
		{50, 3, [4]int{51, -1, -1, 46}},
		{28, 0, [4]int{29, -1, -1, 8}},
		{44, 1, [4]int{45, -1, -1, 24}},
		{56, 2, [4]int{57, -1, 8, 36}},
		{24, 3, [4]int{25, -1, -1, 4}},
		{42, 0, [4]int{43, -1, -1, 22}},
		{13, 1, [4]int{14, -1, -1, -1}},
		{20, 2, [4]int{21, -1, -1, 0}},
		{62, 3, [4]int{63, -1, 14, 42}},
		{60, 0, [4]int{61, -1, -1, 40}},
		{16, 1, [4]int{17, -1, -1, 12}},
		{19, 2, [4]int{-1, 20, -1, 15}},
		{29, 3, [4]int{30, -1, 45, 9}},
		{39, 0, [4]int{-1, 40, -1, 19}},
		{24, 1, [4]int{25, -1, -1, 4}},
		{3, 2, [4]int{-1, 4, -1, -1}},
		{61, 3, [4]int{62, -1, 13, 41}},
		{56, 0, [4]int{57, -1, -1, 36}},
		{21, 1, [4]int{22, -1, 37, 1}},
		{40, 2, [4]int{41, -1, 56, 20}},
		{26, 3, [4]int{27, -1, -1, 6}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
