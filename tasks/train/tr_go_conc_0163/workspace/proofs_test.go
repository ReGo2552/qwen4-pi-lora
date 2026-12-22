package tracedust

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
			"tracedust-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{3},
			[]int{1},
		},
		{
			"tracedust-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{8, 5, 8, 5, 3, 0, 5},
			[]int{1, 1, 1, 1, 1, 0, 1},
		},
		{
			"tracedust-bands2",
			8,
			1,
			3,
			[]int{4, 6, 0, 2, 4, 6, 0, 2},
			[]int{5, 8, 6, 3, 2, 8, 6, 5},
			[]int{1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			"tracedust-flat3",
			2,
			2,
			4,
			[]int{3, 3, 3, 3},
			[]int{7, 7, 2, 1},
			[]int{1, 1, 1, 0},
		},
		{
			"tracedust-check4",
			3,
			7,
			1,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0},
			[]int{2, 0, 6, 4, 4, 1, 8, 7, 3, 0, 5, 8, 1, 2, 8, 5, 1, 1, 4, 0, 4},
			[]int{1, 0, 1, 1, 1, 0, 1, 1, 1, 0, 1, 1, 0, 1, 1, 1, 0, 0, 1, 0, 1},
		},
		{
			"tracedust-uneven5",
			7,
			3,
			2,
			[]int{2, 4, 9, 7, 6, 0, 3, 8, 1, 3, 7, 11, 0, 2, 6, 3, 7, 3, 3, 11, 2},
			[]int{7, 5, 5, 7, 0, 7, 5, 5, 3, 7, 4, 5, 1, 4, 3, 2, 7, 4, 3, 2, 5},
			[]int{1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 0, 1, 1, 1, 1, 1, 1, 1, 1},
		},
		{
			"tracedust-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0},
			[]int{6, 0, 0, 6, 8, 2, 8, 2, 0, 6, 5, 0, 1, 5, 3, 7, 1, 8, 6, 1, 2, 0, 4, 3, 1},
			[]int{1, 0, 0, 1, 1, 1, 1, 1, 0, 1, 1, 0, 0, 1, 1, 1, 0, 1, 1, 0, 1, 0, 1, 1, 0},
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
