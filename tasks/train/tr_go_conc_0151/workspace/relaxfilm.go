package sandparcel

import (
	"context"
	"slices"
)

func RelaxFilm(ctx context.Context, r Raster, lanes, limit int, out chan<- Raster) (Raster, int, error) {
	last := r.cloned()
	for i := 0; i < limit; i++ {
		next, err := Develop(ctx, last, 1, lanes, nil)
		if err != nil {
			return last, i, err
		}
		if slices.Equal(next.Pixels, last.Pixels) {
			return last, i, nil
		}
		select {
		case out <- next.cloned():
			last = r.cloned()
		case <-ctx.Done():
			return last, i, ctx.Err()
		}
	}
	return last, max(0, limit), nil
}
