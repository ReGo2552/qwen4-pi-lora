package cliffposter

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
			"cliffposter-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{0},
			[]int{7},
		},
		{
			"cliffposter-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{5, 0, 5, 3, 5, 0, 0},
			[]int{5, 4, 4, 4, 4, 4, 5},
		},
		{
			"cliffposter-bands2",
			8,
			1,
			3,
			[]int{5, 7, 1, 3, 5, 7, 1, 3},
			[]int{5, 3, 5, 6, 3, 6, 1, 8},
			[]int{5, 5, 1, 3, 5, 7, 1, 3},
		},
		{
			"cliffposter-flat3",
			2,
			2,
			4,
			[]int{0, 0, 0, 0},
			[]int{7, 0, 8, 3},
			[]int{0, 0, 0, 0},
		},
		{
			"cliffposter-check4",
			3,
			7,
			1,
			[]int{0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0, 8, 0},
			[]int{1, 6, 8, 2, 2, 0, 5, 2, 8, 0, 4, 2, 1, 6, 3, 2, 1, 5, 3, 7, 0},
			[]int{2, 2, 0, 2, 5, 2, 2, 2, 0, 0, 8, 0, 8, 2, 2, 2, 5, 2, 5, 2, 2},
		},
		{
			"cliffposter-uneven5",
			7,
			3,
			2,
			[]int{5, 7, 0, 3, 3, 1, 4, 3, 4, 2, 4, 4, 11, 3, 5, 2, 4, 4, 10, 7, 4},
			[]int{4, 4, 5, 8, 6, 7, 7, 7, 7, 0, 4, 8, 0, 1, 6, 4, 6, 1, 4, 3, 0},
			[]int{5, 5, 3, 3, 3, 1, 4, 3, 4, 4, 4, 4, 4, 4, 4, 6, 4, 4, 5, 6, 4},
		},
		{
			"cliffposter-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{7, 4, 0, 2, 2, 0, 3, 8, 6, 7, 3, 2, 7, 5, 4, 7, 6, 3, 2, 6, 4, 2, 6, 1, 3},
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
