package corkedge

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
			"corkedge-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{1},
			[]int{0},
		},
		{
			"corkedge-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{8, 2, 0, 8, 0, 7, 0},
			[]int{0, 1, 1, 0, 1, 1, 0},
		},
		{
			"corkedge-bands2",
			8,
			1,
			3,
			[]int{2, 4, 6, 0, 2, 4, 6, 0},
			[]int{7, 4, 5, 7, 7, 0, 5, 0},
			[]int{2, 2, 2, 0, 0, 0, 2, 2},
		},
		{
			"corkedge-flat3",
			2,
			2,
			4,
			[]int{1, 1, 1, 1},
			[]int{8, 5, 7, 6},
			[]int{0, 0, 0, 0},
		},
		{
			"corkedge-check4",
			3,
			7,
			1,
			[]int{0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0, 5, 0},
			[]int{2, 8, 2, 1, 1, 2, 4, 1, 3, 2, 5, 7, 4, 4, 6, 5, 7, 8, 7, 3, 2},
			[]int{5, 5, 5, 0, 0, 5, 5, 0, 0, 5, 0, 0, 5, 5, 5, 0, 0, 5, 0, 0, 5},
		},
		{
			"corkedge-uneven5",
			7,
			3,
			2,
			[]int{7, 3, 0, 9, 9, 9, 3, 9, 3, 7, 2, 4, 7, 11, 4, 5, 3, 7, 1, 7, 8},
			[]int{1, 4, 8, 6, 2, 0, 8, 0, 8, 1, 3, 1, 4, 5, 8, 2, 5, 2, 5, 7, 7},
			[]int{4, 7, 0, 4, 3, 3, 3, 2, 3, 3, 2, 0, 3, 3, 2, 5, 5, 2, 5, 4, 2},
		},
		{
			"corkedge-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0},
			[]int{6, 1, 7, 1, 1, 1, 4, 8, 4, 0, 2, 8, 6, 6, 4, 1, 3, 8, 3, 7, 2, 5, 2, 1, 5},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 7, 7, 7, 0, 7, 7, 7, 7, 0, 7, 0, 7, 7, 7},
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
