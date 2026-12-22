package hexcrystal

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
			"hexcrystal-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{3},
			[]int{0},
		},
		{
			"hexcrystal-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{0, 8, 3, 8, 1, 0, 7},
			[]int{0, 1, 0, 0, 0, 1, 0},
		},
		{
			"hexcrystal-bands2",
			8,
			1,
			3,
			[]int{5, 7, 1, 3, 5, 7, 1, 3},
			[]int{4, 2, 3, 5, 2, 8, 3, 7},
			[]int{0, 1, 1, 1, 0, 0, 1, 1},
		},
		{
			"hexcrystal-flat3",
			2,
			2,
			4,
			[]int{4, 4, 4, 4},
			[]int{7, 6, 1, 4},
			[]int{0, 0, 0, 0},
		},
		{
			"hexcrystal-check4",
			3,
			7,
			1,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0, 7, 0},
			[]int{6, 3, 0, 1, 0, 1, 8, 4, 0, 2, 6, 3, 4, 5, 2, 6, 4, 0, 0, 4, 6},
			[]int{0, 1, 0, 1, 0, 1, 0, 0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 1, 0, 1, 0},
		},
		{
			"hexcrystal-uneven5",
			7,
			3,
			2,
			[]int{5, 5, 5, 3, 5, 0, 11, 9, 9, 1, 7, 0, 6, 5, 11, 6, 9, 0, 5, 7, 6},
			[]int{6, 1, 5, 0, 3, 2, 6, 3, 8, 5, 6, 1, 6, 3, 1, 4, 6, 0, 7, 6, 3},
			[]int{0, 0, 0, 1, 1, 1, 0, 1, 0, 1, 0, 0, 1, 1, 1, 0, 0, 0, 1, 0, 0},
		},
		{
			"hexcrystal-point6",
			5,
			5,
			3,
			[]int{0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{3, 2, 5, 6, 2, 3, 0, 2, 7, 6, 6, 4, 6, 2, 6, 7, 4, 7, 4, 4, 6, 1, 7, 7, 0},
			[]int{0, 0, 1, 1, 0, 1, 1, 1, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"hexcrystal-lip7",
			4,
			7,
			4,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{3, 6, 5, 7, 1, 2, 7, 8, 3, 2, 7, 4, 5, 6, 7, 8, 7, 2, 0, 5, 7, 0, 0, 4, 8, 2, 8, 5},
			[]int{1, 1, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 0, 1, 1, 1, 0, 0, 0, 0, 0, 0},
		},
		{
			"hexcrystal-bands8",
			6,
			2,
			1,
			[]int{5, 0, 7, 2, 1, 4, 3, 6, 5, 0, 7, 2},
			[]int{4, 2, 1, 3, 8, 4, 2, 2, 6, 2, 7, 1},
			[]int{1, 0, 0, 0, 0, 1, 0, 1, 0, 1, 1, 0},
		},
		{
			"hexcrystal-flat9",
			3,
			3,
			2,
			[]int{4, 4, 4, 4, 4, 4, 4, 4, 4},
			[]int{2, 4, 6, 1, 3, 6, 4, 5, 0},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"hexcrystal-check10",
			2,
			8,
			3,
			[]int{0, 7, 0, 7, 0, 7, 0, 7, 7, 0, 7, 0, 7, 0, 7, 0},
			[]int{2, 4, 0, 3, 6, 7, 5, 3, 4, 7, 2, 1, 7, 0, 5, 2},
			[]int{0, 1, 0, 1, 0, 1, 0, 1, 1, 0, 1, 0, 1, 0, 1, 0},
		},
		{
			"hexcrystal-uneven11",
			5,
			6,
			4,
			[]int{2, 10, 9, 6, 8, 9, 9, 3, 8, 5, 9, 6, 2, 10, 0, 8, 5, 7, 1, 3, 6, 11, 11, 5, 9, 10, 5, 7, 9, 2},
			[]int{0, 0, 2, 7, 6, 2, 2, 8, 7, 7, 3, 4, 1, 6, 0, 8, 6, 4, 5, 3, 1, 5, 0, 6, 5, 4, 4, 4, 3, 5},
			[]int{0, 0, 0, 0, 0, 0, 1, 0, 1, 1, 1, 0, 1, 0, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0},
		},
		{
			"hexcrystal-point12",
			7,
			2,
			1,
			[]int{0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0},
			[]int{8, 6, 6, 0, 7, 6, 7, 5, 0, 8, 1, 0, 6, 1},
			[]int{0, 0, 0, 0, 0, 1, 1, 1, 1, 1, 0, 0, 0, 0},
		},
		{
			"hexcrystal-lip13",
			6,
			5,
			2,
			[]int{5, 4, 4, 4, 5, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4},
			[]int{3, 8, 1, 8, 1, 8, 5, 5, 5, 6, 7, 1, 1, 5, 0, 6, 6, 6, 4, 3, 2, 2, 3, 2, 0, 2, 6, 0, 3, 0},
			[]int{1, 0, 0, 0, 1, 0, 1, 1, 0, 0, 0, 0, 1, 1, 0, 0, 0, 0, 1, 0, 1, 0, 1, 0, 0, 0, 0, 1, 1, 1},
		},
		{
			"hexcrystal-bands14",
			4,
			4,
			3,
			[]int{5, 0, 3, 6, 7, 2, 5, 0, 1, 4, 7, 2, 3, 6, 1, 4},
			[]int{2, 6, 3, 0, 7, 4, 4, 0, 1, 4, 0, 0, 7, 4, 6, 4},
			[]int{0, 0, 1, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 1, 0},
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
