package diamondrelay

import (
	"context"
	"fmt"
	"slices"
	"testing"
)

type trial struct {
	name              string
	rows, cols, ticks int
	ink, guide, want  []int
}

func TestProofExamples(t *testing.T) {
	trials := []trial{
		{
			"diamondrelay-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{0},
			[]int{0},
		},
		{
			"diamondrelay-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{2, 3, 4, 1, 5, 2, 5},
			[]int{5, 4, 4, 4, 4, 4, 5},
		},
		{
			"diamondrelay-bands2",
			8,
			1,
			3,
			[]int{3, 5, 7, 1, 3, 5, 7, 1},
			[]int{1, 6, 0, 0, 1, 5, 8, 7},
			[]int{3, 1, 0, 0, 2, 5, 4, 1},
		},
		{
			"diamondrelay-flat3",
			2,
			2,
			4,
			[]int{5, 5, 5, 5},
			[]int{8, 6, 6, 7},
			[]int{5, 5, 5, 5},
		},
		{
			"diamondrelay-check4",
			3,
			7,
			1,
			[]int{0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0},
			[]int{7, 6, 0, 0, 8, 3, 1, 6, 8, 3, 6, 6, 1, 4, 0, 3, 7, 5, 6, 5, 3},
			[]int{0, 1, 0, 0, 0, 1, 0, 1, 0, 1, 0, 1, 0, 2, 0, 1, 0, 3, 0, 3, 0},
		},
		{
			"diamondrelay-uneven5",
			7,
			3,
			2,
			[]int{7, 11, 2, 6, 9, 5, 3, 4, 8, 3, 4, 9, 1, 9, 9, 11, 10, 11, 5, 7, 0},
			[]int{5, 6, 6, 8, 3, 2, 2, 7, 3, 1, 5, 3, 3, 2, 3, 4, 3, 0, 2, 3, 0},
			[]int{4, 2, 1, 6, 4, 4, 3, 4, 4, 3, 4, 3, 1, 4, 1, 2, 1, 0, 3, 1, 0},
		},
		{
			"diamondrelay-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{4, 1, 8, 1, 5, 5, 8, 5, 0, 5, 2, 8, 4, 7, 8, 8, 2, 3, 1, 7, 3, 4, 0, 8, 3},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"diamondrelay-lip7",
			4,
			7,
			4,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{7, 3, 6, 2, 3, 3, 5, 4, 7, 6, 6, 3, 1, 8, 0, 3, 2, 7, 3, 3, 5, 4, 8, 7, 8, 7, 7, 0},
			[]int{4, 4, 4, 4, 4, 3, 3, 2, 3, 3, 3, 3, 3, 4, 0, 1, 3, 3, 3, 3, 3, 2, 3, 3, 3, 3, 2, 0},
		},
		{
			"diamondrelay-bands8",
			6,
			2,
			1,
			[]int{3, 6, 5, 0, 7, 2, 1, 4, 3, 6, 5, 0},
			[]int{2, 2, 7, 4, 2, 1, 5, 7, 1, 6, 7, 4},
			[]int{3, 3, 2, 0, 4, 2, 1, 3, 3, 1, 2, 0},
		},
		{
			"diamondrelay-flat9",
			3,
			3,
			2,
			[]int{5, 5, 5, 5, 5, 5, 5, 5, 5},
			[]int{3, 4, 2, 7, 5, 2, 7, 6, 4},
			[]int{5, 5, 5, 5, 5, 5, 5, 5, 5},
		},
		{
			"diamondrelay-check10",
			2,
			8,
			3,
			[]int{0, 5, 0, 5, 0, 5, 0, 5, 5, 0, 5, 0, 5, 0, 5, 0},
			[]int{4, 0, 7, 7, 1, 2, 0, 1, 1, 7, 8, 7, 8, 8, 0, 4},
			[]int{0, 0, 0, 2, 0, 3, 0, 2, 2, 0, 3, 0, 3, 0, 0, 0},
		},
		{
			"diamondrelay-uneven11",
			5,
			6,
			4,
			[]int{11, 5, 1, 7, 11, 7, 2, 5, 11, 3, 8, 7, 0, 10, 4, 9, 8, 11, 2, 9, 2, 5, 1, 4, 0, 9, 0, 2, 10, 5},
			[]int{6, 2, 5, 1, 0, 3, 8, 7, 8, 6, 7, 0, 2, 4, 1, 3, 5, 3, 6, 2, 5, 2, 8, 5, 2, 3, 8, 8, 4, 1},
			[]int{1, 4, 1, 2, 0, 1, 2, 4, 4, 3, 2, 0, 0, 2, 4, 4, 4, 1, 1, 4, 2, 4, 1, 4, 0, 1, 0, 2, 2, 2},
		},
		{
			"diamondrelay-point12",
			7,
			2,
			1,
			[]int{0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0},
			[]int{3, 2, 2, 1, 6, 7, 8, 2, 2, 6, 3, 0, 8, 3},
			[]int{0, 0, 0, 0, 0, 0, 0, 3, 0, 0, 0, 0, 0, 0},
		},
		{
			"diamondrelay-lip13",
			6,
			5,
			2,
			[]int{5, 4, 4, 4, 5, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4},
			[]int{6, 1, 7, 0, 7, 8, 4, 0, 6, 2, 4, 2, 3, 6, 5, 1, 5, 2, 8, 1, 2, 5, 1, 0, 0, 7, 3, 3, 2, 4},
			[]int{5, 4, 2, 0, 2, 4, 2, 0, 1, 4, 4, 3, 1, 3, 4, 4, 3, 3, 3, 2, 3, 3, 2, 0, 0, 4, 3, 3, 3, 2},
		},
		{
			"diamondrelay-bands14",
			4,
			4,
			3,
			[]int{3, 6, 1, 4, 5, 0, 3, 6, 7, 2, 5, 0, 1, 4, 7, 2},
			[]int{5, 2, 5, 2, 4, 5, 8, 7, 6, 7, 4, 6, 7, 8, 8, 1},
			[]int{3, 3, 1, 4, 2, 0, 3, 2, 1, 2, 2, 0, 1, 4, 4, 2},
		},
	}
	for _, ex := range trials {
		t.Run(ex.name, func(t *testing.T) {
			for _, lanes := range []int{1, 2, 5, ex.rows + 2} {
				r := Raster{ex.rows, ex.cols, slices.Clone(ex.ink), slices.Clone(ex.guide)}
				seen, err := Develop(context.Background(), r, ex.ticks, lanes, nil)
				if err != nil {
					t.Fatal(err)
				}
				if !slices.Equal(seen.Pixels, ex.want) {
					t.Fatalf("%s, lanes=%d, steps=%d: got %v, expected %v", ex.name, lanes, ex.ticks, seen.Pixels, ex.want)
				}
				if seen.Height != ex.rows || seen.Width != ex.cols || !slices.Equal(seen.Guide, ex.guide) {
					t.Fatal(fmt.Sprintf("render changed metadata for %s", ex.name))
				}
			}
		})
	}
}
