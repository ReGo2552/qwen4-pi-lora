package maskrebuild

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
			"maskrebuild-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{6},
			[]int{6},
		},
		{
			"maskrebuild-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{8, 8, 4, 4, 6, 6, 8},
			[]int{5, 5, 4, 4, 5, 5, 5},
		},
		{
			"maskrebuild-bands2",
			8,
			1,
			3,
			[]int{2, 4, 6, 0, 2, 4, 6, 0},
			[]int{1, 2, 3, 3, 0, 6, 6, 7},
			[]int{1, 2, 3, 3, 0, 6, 6, 6},
		},
		{
			"maskrebuild-flat3",
			2,
			2,
			4,
			[]int{3, 3, 3, 3},
			[]int{7, 8, 1, 0},
			[]int{3, 3, 1, 0},
		},
		{
			"maskrebuild-check4",
			3,
			7,
			1,
			[]int{0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0, 4, 0},
			[]int{2, 0, 7, 3, 7, 2, 3, 2, 0, 5, 1, 0, 6, 6, 1, 8, 1, 6, 1, 1, 8},
			[]int{2, 0, 4, 3, 4, 2, 3, 2, 0, 4, 1, 0, 4, 4, 1, 4, 1, 4, 1, 1, 4},
		},
		{
			"maskrebuild-uneven5",
			7,
			3,
			2,
			[]int{3, 6, 5, 5, 0, 7, 1, 7, 8, 0, 9, 5, 1, 7, 0, 4, 2, 9, 8, 0, 10},
			[]int{7, 2, 8, 0, 1, 7, 3, 7, 8, 7, 7, 7, 4, 5, 2, 5, 7, 8, 2, 4, 6},
			[]int{6, 2, 7, 0, 1, 7, 3, 7, 8, 7, 7, 7, 4, 5, 2, 5, 7, 8, 2, 4, 6},
		},
		{
			"maskrebuild-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{8, 6, 7, 7, 0, 6, 2, 1, 0, 7, 3, 0, 2, 8, 7, 7, 5, 0, 3, 3, 1, 4, 0, 1, 7},
			[]int{3, 0, 0, 0, 0, 3, 2, 0, 0, 0, 3, 0, 0, 0, 0, 7, 5, 0, 0, 0, 1, 4, 0, 0, 0},
		},
		{
			"maskrebuild-lip7",
			4,
			7,
			4,
			[]int{5, 4, 4, 4, 4, 4, 5, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4, 4, 3, 3, 3, 3, 3, 4},
			[]int{2, 8, 4, 3, 7, 3, 7, 2, 8, 4, 7, 6, 3, 7, 2, 7, 2, 0, 4, 8, 0, 6, 8, 7, 8, 1, 8, 2},
			[]int{2, 5, 4, 3, 4, 3, 5, 2, 5, 4, 4, 4, 3, 5, 2, 5, 2, 0, 4, 4, 0, 4, 5, 4, 4, 1, 4, 2},
		},
		{
			"maskrebuild-bands8",
			6,
			2,
			1,
			[]int{2, 5, 4, 7, 6, 1, 0, 3, 2, 5, 4, 7},
			[]int{4, 5, 0, 8, 2, 2, 5, 6, 1, 1, 6, 2},
			[]int{4, 5, 0, 7, 2, 2, 5, 5, 1, 1, 6, 2},
		},
		{
			"maskrebuild-flat9",
			3,
			3,
			2,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
			[]int{6, 5, 8, 0, 8, 7, 3, 7, 3},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0},
		},
		{
			"maskrebuild-check10",
			2,
			8,
			3,
			[]int{0, 4, 0, 4, 0, 4, 0, 4, 4, 0, 4, 0, 4, 0, 4, 0},
			[]int{1, 6, 2, 4, 8, 3, 3, 6, 5, 8, 6, 8, 2, 4, 0, 3},
			[]int{1, 4, 2, 4, 4, 3, 3, 4, 4, 4, 4, 4, 2, 4, 0, 3},
		},
		{
			"maskrebuild-uneven11",
			5,
			6,
			4,
			[]int{1, 0, 1, 8, 10, 0, 10, 4, 8, 8, 5, 6, 1, 7, 3, 1, 9, 4, 1, 7, 7, 11, 4, 1, 10, 4, 6, 3, 8, 0},
			[]int{1, 6, 6, 2, 8, 8, 4, 0, 7, 5, 8, 1, 4, 3, 5, 1, 6, 7, 7, 8, 2, 7, 1, 3, 8, 6, 7, 6, 4, 0},
			[]int{1, 6, 6, 2, 8, 8, 4, 0, 7, 5, 8, 1, 4, 3, 5, 1, 6, 7, 7, 7, 2, 7, 1, 3, 8, 6, 7, 6, 4, 0},
		},
		{
			"maskrebuild-point12",
			7,
			2,
			1,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7},
			[]int{4, 5, 3, 1, 0, 2, 0, 0, 5, 3, 0, 1, 0, 6},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 0, 6},
		},
		{
			"maskrebuild-lip13",
			6,
			5,
			2,
			[]int{5, 4, 4, 4, 5, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4, 4, 3, 3, 3, 4},
			[]int{8, 2, 8, 8, 4, 0, 4, 4, 7, 8, 7, 0, 7, 7, 7, 2, 1, 8, 5, 6, 3, 0, 7, 8, 4, 6, 6, 6, 2, 4},
			[]int{5, 2, 5, 5, 4, 0, 4, 4, 5, 5, 4, 0, 4, 4, 5, 2, 1, 4, 4, 4, 3, 0, 4, 4, 4, 4, 4, 4, 2, 4},
		},
		{
			"maskrebuild-bands14",
			4,
			4,
			3,
			[]int{2, 5, 0, 3, 4, 7, 2, 5, 6, 1, 4, 7, 0, 3, 6, 1},
			[]int{1, 1, 1, 3, 2, 2, 7, 3, 8, 1, 3, 8, 0, 0, 0, 1},
			[]int{1, 1, 1, 3, 2, 2, 7, 3, 6, 1, 3, 7, 0, 0, 0, 1},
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
