package registerfork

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
			Query{45, 53, 45, 5, 0},
			0, []int{0},
		},
		{
			Query{43, 16, 43, 6, 1},
			0, []int{0},
		},
		{
			Query{22, 47, 21, 8, 2},
			3, []int{0},
		},
		{
			Query{27, 45, 31, 7, 3},
			2, []int{0},
		},
		{
			Query{16, 30, 20, 7, 0},
			2, []int{0},
		},
		{
			Query{8, 49, 8, 3, 1},
			0, []int{0},
		},
		{
			Query{31, 57, 27, 6, 2},
			-1, []int{},
		},
		{
			Query{37, 18, 0, 4, 3},
			-1, []int{},
		},
		{
			Query{24, 34, 28, 6, 0},
			6, []int{0},
		},
		{
			Query{38, 6, 35, 8, 1},
			4, []int{1},
		},
		{
			Query{55, 43, 40, 3, 2},
			1, []int{1},
		},
		{
			Query{34, 34, 43, 7, 3},
			4, []int{0, 1},
		},
		{
			Query{8, 15, 31, 8, 0},
			-1, []int{},
		},
		{
			Query{42, 8, 42, 0, 1},
			0, []int{0},
		},
		{
			Query{43, 50, 44, 8, 2},
			3, []int{0},
		},
		{
			Query{35, 27, 15, 4, 3},
			2, []int{0},
		},
		{
			Query{53, 5, 54, 8, 0},
			6, []int{0},
		},
		{
			Query{26, 50, 61, 4, 1},
			-1, []int{},
		},
		{
			Query{27, 27, 33, 0, 2},
			-1, []int{},
		},
		{
			Query{18, 25, 25, 3, 3},
			0, []int{1},
		},
		{
			Query{56, 23, 20, 8, 0},
			1, []int{1},
		},
		{
			Query{48, 43, 27, 4, 1},
			1, []int{1},
		},
		{
			Query{0, 0, 23, 5, 2},
			-1, []int{},
		},
		{
			Query{49, 40, 39, 1, 3},
			-1, []int{},
		},
		{
			Query{35, 41, 19, 7, 0},
			1, []int{0},
		},
		{
			Query{58, 24, 62, 7, 1},
			6, []int{0},
		},
		{
			Query{49, 47, 49, 3, 2},
			0, []int{0},
		},
		{
			Query{45, 34, 49, 2, 3},
			-1, []int{},
		},
		{
			Query{13, 20, 10, 4, 0},
			4, []int{0},
		},
		{
			Query{35, 8, 17, 0, 1},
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
		{17, 0, [4]int{18, 20, -1, 1}},
		{59, 1, [4]int{-1, 62, 47, 43}},
		{31, 2, [4]int{28, -1, -1, 47}},
		{59, 3, [4]int{-1, 62, 47, -1}},
		{15, 0, [4]int{12, -1, -1, -1}},
		{21, 1, [4]int{22, -1, 21, -1}},
		{61, 2, [4]int{-1, -1, -1, 45}},
		{62, 3, [4]int{-1, -1, -1, -1}},
		{26, 0, [4]int{27, -1, 38, 10}},
		{37, 1, [4]int{38, -1, 25, 21}},
		{6, 2, [4]int{7, 9, 18, 22}},
		{28, 3, [4]int{29, -1, -1, 44}},
		{62, 0, [4]int{-1, -1, 62, 46}},
		{58, 1, [4]int{-1, -1, -1, 42}},
		{51, 2, [4]int{-1, 54, -1, 35}},
		{5, 3, [4]int{6, -1, 17, 21}},
		{3, 0, [4]int{0, 6, -1, -1}},
		{52, 1, [4]int{-1, -1, -1, 36}},
		{63, 2, [4]int{-1, -1, -1, 47}},
		{32, 3, [4]int{33, -1, -1, 48}},
		{5, 0, [4]int{6, -1, -1, -1}},
		{50, 1, [4]int{-1, 53, -1, 34}},
		{28, 2, [4]int{29, -1, 52, 44}},
		{57, 3, [4]int{-1, -1, 45, -1}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
