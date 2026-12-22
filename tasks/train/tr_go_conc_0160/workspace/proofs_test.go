package lensweave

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
			"lensweave-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{4},
			[]int{7},
		},
		{
			"lensweave-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{3, 1, 4, 6, 6, 0, 7},
			[]int{5, 4, 4, 4, 4, 4, 5},
		},
		{
			"lensweave-bands2",
			8,
			1,
			3,
			[]int{1, 3, 5, 7, 1, 3, 5, 7},
			[]int{0, 8, 8, 7, 6, 0, 6, 7},
			[]int{1, 3, 5, 7, 1, 3, 5, 7},
		},
		{
			"lensweave-flat3",
			2,
			2,
			4,
			[]int{5, 5, 5, 5},
			[]int{8, 1, 1, 8},
			[]int{5, 5, 5, 5},
		},
		{
			"lensweave-check4",
			3,
			7,
			1,
			[]int{0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0},
			[]int{5, 5, 0, 5, 6, 8, 1, 8, 8, 2, 8, 0, 6, 0, 6, 1, 4, 3, 8, 7, 0},
			[]int{1, 1, 2, 1, 2, 1, 1, 1, 2, 1, 2, 1, 2, 1, 1, 1, 2, 1, 2, 1, 1},
		},
		{
			"lensweave-uneven5",
			7,
			3,
			2,
			[]int{6, 0, 1, 1, 4, 1, 1, 0, 0, 6, 8, 6, 5, 2, 2, 11, 3, 3, 10, 2, 4},
			[]int{8, 1, 2, 7, 5, 2, 0, 0, 3, 4, 3, 0, 2, 5, 7, 4, 8, 4, 5, 3, 3},
			[]int{3, 1, 1, 2, 1, 0, 0, 0, 0, 6, 6, 6, 3, 3, 2, 7, 2, 2, 9, 2, 3},
		},
		{
			"lensweave-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0},
			[]int{8, 6, 3, 3, 8, 8, 8, 3, 6, 2, 1, 0, 1, 3, 3, 7, 8, 0, 4, 1, 2, 1, 1, 4, 8},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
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
