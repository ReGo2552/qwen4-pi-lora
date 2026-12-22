package spiralribbon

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
			"spiralribbon-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{3},
			[]int{3},
		},
		{
			"spiralribbon-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{1, 4, 3, 4, 7, 5, 8},
			[]int{1, 1, 0, 0, 0, 1, 1},
		},
		{
			"spiralribbon-bands2",
			8,
			1,
			3,
			[]int{0, 2, 4, 6, 0, 2, 4, 6},
			[]int{2, 8, 8, 5, 7, 7, 2, 4},
			[]int{0, 2, 0, 2, 0, 2, 0, 2},
		},
		{
			"spiralribbon-flat3",
			2,
			2,
			4,
			[]int{2, 2, 2, 2},
			[]int{8, 5, 8, 1},
			[]int{2, 2, 2, 2},
		},
		{
			"spiralribbon-check4",
			3,
			7,
			1,
			[]int{0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0, 3, 0},
			[]int{3, 1, 3, 8, 3, 1, 6, 0, 6, 4, 0, 2, 7, 7, 7, 3, 7, 5, 7, 7, 5},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"spiralribbon-uneven5",
			7,
			3,
			2,
			[]int{7, 2, 10, 5, 7, 0, 11, 6, 11, 1, 11, 8, 3, 7, 3, 4, 0, 4, 4, 9, 2},
			[]int{5, 0, 8, 1, 5, 5, 8, 6, 8, 5, 6, 1, 2, 2, 5, 5, 8, 4, 5, 8, 7},
			[]int{0, 0, 0, 3, 0, 0, 1, 0, 1, 1, 0, 0, 1, 1, 1, 1, 2, 2, 1, 3, 2},
		},
		{
			"spiralribbon-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{0, 1, 4, 6, 4, 1, 0, 4, 1, 1, 4, 6, 7, 4, 4, 0, 0, 3, 4, 8, 6, 3, 2, 2, 2},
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
