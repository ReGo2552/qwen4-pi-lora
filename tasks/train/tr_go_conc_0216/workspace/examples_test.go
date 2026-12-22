package frictiondial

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
			Query{26, 27, 26, 7, 0},
			0, []int{},
		},
		{
			Query{13, 3, 63, 5, 1},
			3, []int{0},
		},
		{
			Query{19, 59, 54, 4, 2},
			-1, []int{},
		},
		{
			Query{59, 17, 4, 1, 3},
			-1, []int{},
		},
		{
			Query{61, 4, 7, 0, 0},
			-1, []int{},
		},
		{
			Query{48, 34, 63, 6, 1},
			5, []int{0, 2},
		},
		{
			Query{15, 59, 21, 3, 2},
			-1, []int{},
		},
		{
			Query{36, 37, 52, 4, 3},
			1, []int{2},
		},
		{
			Query{32, 27, 58, 5, 0},
			4, []int{0},
		},
		{
			Query{49, 39, 0, 2, 1},
			-1, []int{},
		},
		{
			Query{53, 44, 24, 1, 2},
			-1, []int{},
		},
		{
			Query{34, 34, 19, 8, 3},
			7, []int{0},
		},
		{
			Query{58, 5, 62, 3, 0},
			3, []int{0, 2},
		},
		{
			Query{33, 9, 33, 6, 1},
			0, []int{},
		},
		{
			Query{28, 41, 58, 1, 2},
			-1, []int{},
		},
		{
			Query{36, 61, 63, 7, 3},
			5, []int{0},
		},
		{
			Query{58, 51, 59, 7, 0},
			1, []int{0},
		},
		{
			Query{16, 41, 48, 2, 1},
			-1, []int{},
		},
		{
			Query{62, 13, 63, 4, 2},
			1, []int{0},
		},
		{
			Query{28, 36, 3, 3, 3},
			-1, []int{},
		},
		{
			Query{51, 34, 56, 4, 0},
			-1, []int{},
		},
		{
			Query{51, 15, 30, 3, 1},
			-1, []int{},
		},
		{
			Query{1, 1, 60, 1, 2},
			-1, []int{},
		},
		{
			Query{22, 17, 17, 8, 3},
			5, []int{1},
		},
		{
			Query{14, 31, 28, 6, 0},
			3, []int{0},
		},
		{
			Query{44, 62, 24, 5, 1},
			-1, []int{},
		},
		{
			Query{62, 19, 62, 1, 2},
			0, []int{},
		},
		{
			Query{43, 38, 40, 6, 3},
			1, []int{0, 3},
		},
		{
			Query{31, 41, 20, 4, 0},
			-1, []int{},
		},
		{
			Query{39, 3, 5, 8, 1},
			4, []int{0, 2},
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
		{3, 0, [4]int{0, 3, -1, -1}},
		{25, 1, [4]int{26, 17, 41, 38}},
		{56, 2, [4]int{57, 60, 8, 47}},
		{36, 3, [4]int{37, 40, 52, -1}},
		{20, 0, [4]int{21, 24, -1, 23}},
		{2, 1, [4]int{3, 14, -1, -1}},
		{14, 2, [4]int{15, 10, 30, 49}},
		{63, 3, [4]int{60, 63, -1, 60}},
		{7, 0, [4]int{4, 7, 23, -1}},
		{22, 1, [4]int{23, 18, -1, -1}},
		{49, 2, [4]int{50, 57, 1, -1}},
		{20, 3, [4]int{21, 24, -1, -1}},
		{2, 0, [4]int{3, 14, -1, 1}},
		{32, 1, [4]int{33, 36, 48, -1}},
		{37, 2, [4]int{38, 45, 53, -1}},
		{29, 3, [4]int{30, 21, 45, 54}},
		{19, 0, [4]int{16, 19, 35, -1}},
		{41, 1, [4]int{42, 33, -1, 42}},
		{62, 2, [4]int{63, 58, -1, 61}},
		{7, 3, [4]int{4, 7, 23, 16}},
		{30, 0, [4]int{31, 26, 46, 53}},
		{28, 1, [4]int{29, 16, 44, -1}},
		{0, 2, [4]int{1, 4, -1, 3}},
		{14, 3, [4]int{15, 10, 30, -1}},
	} {
		for op, want := range r.ends {
			got, ok := advance(decode(r.id), op, r.dial)
			if ok != (want >= 0) || ok && sCode(got) != want {
				t.Fatalf("state=%d dial=%d key=%d: (%v,%v) want code=%d", r.id, r.dial, op, got, ok, want)
			}
		}
	}
}
