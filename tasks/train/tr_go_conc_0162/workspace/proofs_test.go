package paperweir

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
			"paperweir-point0",
			1,
			1,
			1,
			[]int{7},
			[]int{2},
			[]int{7},
		},
		{
			"paperweir-lip1",
			1,
			7,
			2,
			[]int{5, 4, 4, 4, 4, 4, 5},
			[]int{3, 3, 6, 1, 2, 0, 7},
			[]int{5, 4, 4, 4, 4, 4, 5},
		},
		{
			"paperweir-bands2",
			8,
			1,
			3,
			[]int{3, 5, 7, 1, 3, 5, 7, 1},
			[]int{2, 7, 3, 1, 0, 3, 0, 3},
			[]int{3, 5, 7, 1, 3, 5, 7, 1},
		},
		{
			"paperweir-flat3",
			2,
			2,
			4,
			[]int{3, 3, 3, 3},
			[]int{3, 3, 0, 1},
			[]int{3, 3, 3, 3},
		},
		{
			"paperweir-check4",
			3,
			7,
			1,
			[]int{0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0, 6, 0},
			[]int{3, 5, 5, 5, 7, 6, 0, 7, 3, 1, 0, 5, 1, 5, 6, 7, 6, 3, 8, 8, 7},
			[]int{1, 5, 1, 5, 1, 5, 0, 5, 1, 5, 1, 5, 1, 6, 1, 5, 1, 5, 1, 5, 0},
		},
		{
			"paperweir-uneven5",
			7,
			3,
			2,
			[]int{7, 2, 8, 8, 5, 9, 3, 6, 0, 4, 1, 9, 4, 7, 0, 2, 6, 0, 11, 7, 11},
			[]int{0, 0, 8, 4, 8, 0, 5, 1, 4, 8, 8, 6, 8, 5, 3, 8, 1, 4, 2, 8, 3},
			[]int{6, 4, 7, 7, 7, 8, 3, 4, 2, 4, 3, 7, 4, 5, 2, 3, 4, 1, 10, 9, 10},
		},
		{
			"paperweir-point6",
			5,
			5,
			3,
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 7, 0, 0},
			[]int{7, 5, 5, 3, 7, 6, 2, 8, 7, 4, 5, 6, 8, 2, 2, 8, 6, 2, 1, 4, 1, 8, 1, 3, 0},
			[]int{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 2, 4, 1, 0},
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
