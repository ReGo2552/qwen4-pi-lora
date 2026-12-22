package sandparcel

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
			"sandparcel-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{6},
			[]int{3},
		},
		{
			"sandparcel-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{2, 6, 4, 5, 6, 4, 8},
			[]int{2, 2, 2, 2, 2, 2, 2},
		},
		{
			"sandparcel-bands2",
			8,
			1,
			3,
			[]int{0, 2, 4, 6, 0, 2, 4, 6},
			[]int{0, 6, 3, 3, 8, 3, 3, 5},
			[]int{0, 3, 1, 3, 1, 3, 1, 3},
		},
		{
			"sandparcel-flat3",
			2,
			2,
			4,
			[]int{1, 1, 1, 1},
			[]int{8, 0, 3, 5},
			[]int{1, 1, 1, 1},
		},
		{
			"sandparcel-check4",
			3,
			7,
			1,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
			[]int{8, 6, 2, 3, 1, 3, 3, 3, 2, 6, 0, 3, 3, 7, 0, 2, 0, 3, 0, 5, 4},
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0, 2, 0},
		},
		{
			"sandparcel-uneven5",
			7,
			3,
			2,
			[]int{1, 9, 4, 11, 1, 5, 6, 0, 10, 6, 6, 6, 7, 3, 1, 0, 7, 0, 4, 9, 0},
			[]int{6, 8, 6, 5, 1, 1, 5, 6, 5, 1, 6, 2, 3, 3, 3, 5, 6, 2, 8, 3, 2},
			[]int{5, 3, 3, 6, 2, 5, 2, 7, 5, 4, 3, 2, 2, 5, 4, 5, 2, 2, 2, 4, 2},
		},
		{
			"sandparcel-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{4, 7, 0, 5, 7, 8, 7, 4, 1, 2, 4, 8, 0, 7, 8, 1, 8, 5, 8, 4, 5, 5, 5, 7, 1},
			[]int{0, 0, 1, 3, 1, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"sandparcel-lip7",
			4,
			7,
			4,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{6, 8, 4, 1, 5, 1, 0, 1, 8, 6, 6, 1, 4, 5, 8, 2, 7, 5, 8, 2, 0, 6, 7, 3, 3, 0, 0, 5},
			[]int{3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 3, 2, 2, 2, 2, 2, 2, 2},
		},
		{
			"sandparcel-bands8",
			6,
			2,
			1,
			[]int{0, 3, 2, 5, 4, 7, 6, 1, 0, 3, 2, 5},
			[]int{6, 6, 7, 6, 7, 7, 6, 8, 5, 7, 8, 0},
			[]int{0, 4, 4, 2, 2, 5, 3, 3, 1, 4, 3, 1},
		},
		{
			"sandparcel-flat9",
			3,
			3,
			2,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{8, 8, 8, 5, 1, 8, 5, 6, 4},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"sandparcel-check10",
			2,
			8,
			3,
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 2, 0, 2, 0, 2, 0, 2, 0},
			[]int{7, 5, 6, 8, 6, 7, 7, 6, 5, 2, 6, 7, 5, 2, 2, 4},
			[]int{0, 2, 0, 2, 0, 2, 0, 2, 2, 0, 2, 0, 2, 0, 2, 0},
		},
		{
			"sandparcel-uneven11",
			5,
			6,
			4,
			[]int{7, 1, 8, 10, 1, 8, 8, 4, 1, 9, 0, 8, 7, 7, 11, 0, 9, 4, 0, 2, 1, 2, 0, 10, 0, 1, 6, 1, 11, 1},
			[]int{0, 6, 8, 1, 0, 8, 7, 5, 3, 8, 4, 0, 3, 5, 4, 7, 7, 0, 4, 1, 0, 5, 0, 2, 5, 1, 2, 6, 5, 1},
			[]int{4, 1, 5, 2, 5, 4, 4, 3, 3, 4, 3, 2, 1, 6, 4, 4, 4, 5, 4, 2, 5, 3, 6, 2, 0, 4, 0, 3, 2, 3},
		},
		{
			"sandparcel-point12",
			7,
			2,
			1,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0},
			[]int{7, 4, 6, 8, 0, 2, 3, 7, 2, 8, 2, 7, 7, 7},
			[]int{0, 0, 0, 0, 0, 0, 0, 1, 1, 3, 0, 1, 0, 0},
		},
		{
			"sandparcel-lip13",
			6,
			5,
			2,
			[]int{5, 4, 4, 4, 5, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4},
			[]int{6, 1, 0, 8, 5, 7, 0, 4, 0, 8, 2, 1, 2, 8, 1, 3, 2, 6, 1, 7, 8, 5, 5, 2, 8, 7, 5, 1, 5, 2},
			[]int{3, 3, 3, 3, 3, 3, 3, 2, 3, 3, 3, 2, 6, 2, 3, 3, 2, 5, 2, 3, 3, 2, 5, 2, 3, 2, 1, 5, 1, 2},
		},
		{
			"sandparcel-bands14",
			4,
			4,
			3,
			[]int{0, 3, 6, 1, 2, 5, 0, 3, 4, 7, 2, 5, 6, 1, 4, 7},
			[]int{6, 2, 1, 7, 5, 4, 1, 0, 2, 5, 0, 4, 1, 8, 2, 0},
			[]int{2, 2, 4, 3, 2, 2, 1, 2, 1, 5, 5, 1, 1, 3, 0, 3},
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
