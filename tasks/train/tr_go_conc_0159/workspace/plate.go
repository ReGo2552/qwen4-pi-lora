package spiralribbon

import (
	"errors"
	"fmt"
)

type Raster struct {
	Height int
	Width  int
	Pixels []int
	Guide  []int
}

var ErrShape = errors.New("invalid raster plane")

func (r Raster) Validate() error {
	if r.Height <= 0 || r.Width <= 0 {
		return fmt.Errorf("%w: %d by %d", ErrShape, r.Height, r.Width)
	}
	if r.Height > 1024 || r.Width > 1024 {
		return fmt.Errorf("%w: oversized extent", ErrShape)
	}
	n := r.Height * r.Width
	if len(r.Pixels) != n || len(r.Guide) != n {
		return fmt.Errorf("%w: plane lengths %d, %d (want %d)", ErrShape, len(r.Pixels), len(r.Guide), n)
	}
	for i := range r.Pixels {
		if r.Pixels[i] < 0 || r.Pixels[i] > 255 {
			return fmt.Errorf("%w: level at %d", ErrShape, i)
		}
		if r.Guide[i] < 0 || r.Guide[i] > 255 {
			return fmt.Errorf("%w: guide at %d", ErrShape, i)
		}
	}
	return nil
}
func (r Raster) cloned() Raster {
	return Raster{Height: r.Height, Width: r.Width, Pixels: append([]int(nil), r.Pixels...), Guide: append([]int(nil), r.Guide...)}
}

type vector [2]int

var cross = []vector{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
var diags = []vector{{-1, -1}, {-1, 1}, {1, -1}, {1, 1}}
var around = append(append([]vector{}, cross...), diags...)

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
func order(xs []int) {
	for i := 1; i < len(xs); i++ {
		x := xs[i]
		j := i
		for j > 0 && xs[j-1] > x {
			xs[j] = xs[j-1]
			j--
		}
		xs[j] = x
	}
}
