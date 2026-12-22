package frostplate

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
			"frostplate-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{2},
			[]int{7},
		},
		{
			"frostplate-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{8, 4, 1, 5, 1, 0, 4},
			[]int{5, 0, 4, 4, 4, 0, 5},
		},
		{
			"frostplate-bands2",
			8,
			1,
			3,
			[]int{7, 1, 3, 5, 7, 1, 3, 5},
			[]int{5, 1, 8, 3, 7, 2, 2, 1},
			[]int{7, 1, 3, 5, 7, 0, 0, 5},
		},
		{
			"frostplate-flat3",
			2,
			2,
			4,
			[]int{3, 3, 3, 3},
			[]int{2, 5, 8, 3},
			[]int{3, 3, 3, 3},
		},
		{
			"frostplate-check4",
			3,
			7,
			1,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
			[]int{8, 6, 6, 2, 5, 2, 6, 5, 2, 2, 7, 8, 8, 7, 7, 0, 8, 2, 4, 0, 8},
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
		},
		{
			"frostplate-uneven5",
			7,
			3,
			2,
			[]int{2, 8, 3, 11, 5, 8, 3, 3, 1, 7, 4, 11, 5, 3, 1, 11, 0, 7, 8, 0, 3},
			[]int{5, 8, 2, 1, 6, 3, 4, 4, 3, 4, 0, 5, 6, 6, 2, 1, 0, 6, 8, 8, 7},
			[]int{0, 8, 0, 11, 0, 8, 3, 0, 0, 7, 0, 11, 0, 0, 0, 11, 0, 7, 8, 0, 3},
		},
		{
			"frostplate-point6",
			5,
			5,
			3,
			[]int{0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{4, 7, 5, 5, 3, 2, 3, 6, 4, 3, 5, 1, 0, 3, 4, 8, 2, 7, 0, 3, 3, 6, 4, 8, 7},
			[]int{0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"frostplate-lip7",
			4,
			7,
			4,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{0, 5, 8, 8, 7, 2, 0, 0, 6, 8, 2, 6, 0, 5, 6, 6, 0, 3, 4, 1, 1, 2, 0, 6, 8, 0, 3, 7},
			[]int{5, 4, 0, 0, 4, 4, 5, 4, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 4, 0, 0, 0, 0, 0, 0, 4},
		},
		{
			"frostplate-bands8",
			6,
			2,
			1,
			[]int{7, 2, 1, 4, 3, 6, 5, 0, 7, 2, 1, 4},
			[]int{4, 6, 4, 3, 3, 1, 8, 3, 2, 3, 1, 6},
			[]int{7, 0, 0, 4, 0, 6, 5, 0, 7, 2, 1, 4},
		},
		{
			"frostplate-flat9",
			3,
			3,
			2,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{5, 6, 4, 6, 0, 2, 8, 6, 5},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"frostplate-check10",
			2,
			8,
			3,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 2, 0, 2, 0, 2, 0, 2, 0},
			[]int{2, 8, 5, 3, 5, 0, 2, 6, 4, 6, 4, 7, 2, 5, 3, 0},
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 2, 0, 2, 0, 2, 0, 0, 0},
		},
		{
			"frostplate-uneven11",
			5,
			6,
			4,
			[]int{4, 10, 0, 11, 8, 11, 2, 6, 2, 3, 0, 4, 3, 4, 8, 11, 0, 8, 3, 1, 3, 3, 10, 5, 2, 11, 5, 7, 9, 11},
			[]int{0, 4, 2, 4, 2, 8, 6, 3, 8, 4, 7, 3, 5, 3, 2, 5, 2, 8, 7, 7, 5, 3, 2, 7, 5, 2, 6, 6, 3, 1},
			[]int{0, 10, 0, 11, 8, 11, 0, 6, 0, 3, 0, 4, 3, 4, 8, 11, 0, 8, 0, 0, 0, 0, 10, 0, 2, 11, 5, 7, 9, 11},
		},
		{
			"frostplate-point12",
			7,
			2,
			1,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0},
			[]int{0, 3, 6, 4, 3, 2, 1, 1, 2, 8, 1, 7, 0, 8},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0},
		},
		{
			"frostplate-lip13",
			6,
			5,
			2,
			[]int{5, 4, 4, 4, 5, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4},
			[]int{7, 6, 1, 6, 8, 4, 3, 3, 7, 7, 4, 1, 0, 5, 8, 6, 8, 1, 1, 6, 0, 3, 5, 1, 3, 6, 5, 8, 2, 5},
			[]int{5, 4, 4, 4, 5, 4, 0, 0, 0, 4, 4, 0, 0, 0, 4, 0, 0, 0, 0, 0, 4, 0, 0, 0, 4, 0, 0, 0, 0, 4},
		},
		{
			"frostplate-bands14",
			4,
			4,
			3,
			[]int{7, 2, 5, 0, 1, 4, 7, 2, 3, 6, 1, 4, 5, 0, 3, 6},
			[]int{1, 6, 4, 7, 5, 2, 1, 4, 6, 8, 7, 5, 7, 3, 4, 8},
			[]int{7, 0, 5, 0, 0, 0, 7, 0, 0, 6, 0, 0, 0, 0, 0, 6},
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
