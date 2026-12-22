package glosschess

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
			"glosschess-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{4},
			[]int{7},
		},
		{
			"glosschess-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{0, 1, 4, 6, 6, 5, 4},
			[]int{5, 4, 4, 4, 4, 4, 5},
		},
		{
			"glosschess-bands2",
			8,
			1,
			3,
			[]int{6, 0, 2, 4, 6, 0, 2, 4},
			[]int{2, 5, 4, 2, 3, 3, 4, 0},
			[]int{6, 2, 2, 4, 4, 2, 2, 4},
		},
		{
			"glosschess-flat3",
			2,
			2,
			4,
			[]int{4, 4, 4, 4},
			[]int{8, 8, 0, 8},
			[]int{4, 4, 4, 4},
		},
		{
			"glosschess-check4",
			3,
			7,
			1,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
			[]int{3, 3, 0, 2, 0, 0, 7, 8, 7, 4, 0, 7, 0, 0, 7, 5, 7, 2, 6, 1, 1},
			[]int{0, 2, 2, 2, 2, 2, 0, 2, 2, 2, 2, 2, 2, 2, 0, 2, 0, 2, 2, 2, 0},
		},
		{
			"glosschess-uneven5",
			7,
			3,
			2,
			[]int{6, 8, 8, 7, 3, 3, 2, 9, 0, 11, 7, 6, 4, 0, 11, 6, 0, 5, 5, 0, 8},
			[]int{7, 2, 1, 4, 1, 2, 4, 3, 8, 0, 4, 3, 0, 3, 7, 0, 7, 4, 6, 8, 1},
			[]int{6, 8, 8, 7, 8, 3, 2, 8, 0, 11, 7, 6, 4, 0, 6, 6, 0, 5, 5, 5, 8},
		},
		{
			"glosschess-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{7, 1, 5, 3, 3, 0, 6, 1, 7, 0, 2, 3, 1, 3, 3, 4, 5, 1, 3, 3, 5, 7, 0, 2, 3},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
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
