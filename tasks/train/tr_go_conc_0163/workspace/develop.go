package tracedust

import (
	"context"
	"errors"
	"sync"
)

type OnTile func(ctx context.Context, tick, first, past int) error
type band struct{ first, past int }

func cuts(rows, lanes int) []band {
	lanes = min(rows, max(lanes, 1))
	parts := make([]band, 0, lanes)
	for lane := 0; lane < lanes; lane++ {
		a, b := rows*lane/lanes, rows*(lane+1)/lanes
		if lane == 0 || b-a > 1 {
			parts = append(parts, band{a, b})
		}
	}
	return parts
}

// Develop uses a phase barrier. Hooks may run concurrently but the next tick
// must see every completed write. No slice from the caller is written to.
func Develop(ctx context.Context, input Raster, ticks, lanes int, hook OnTile) (Raster, error) {
	if err := input.Validate(); err != nil {
		return Raster{}, err
	}
	if ticks < 0 {
		return Raster{}, errors.New("negative tick count")
	}
	if err := ctx.Err(); err != nil {
		return Raster{}, err
	}
	cur := input.cloned()
	next := make([]int, len(cur.Pixels))
	parts := cuts(input.Height, lanes)
	for t := 0; t < ticks; t++ {
		if err := runPhase(ctx, cur, next, t, parts, hook); err != nil {
			return Raster{}, err
		}
		cur.Pixels, next = next, cur.Pixels
	}
	return cur, nil
}
func runPhase(ctx context.Context, cur Raster, next []int, tick int, parts []band, hook OnTile) error {
	phase, stop := context.WithCancelCause(ctx)
	defer stop(nil)
	var workers sync.WaitGroup
	for _, part := range parts {
		part := part
		workers.Add(1)
		go func() {
			defer workers.Done()
			if hook != nil {
				if err := hook(phase, tick, part.first, part.past); err != nil {
					stop(err)
					return
				}
			}
			for row := part.first; row < part.past; row++ {
				if phase.Err() != nil {
					return
				}
				paintRow(cur, next, tick, row)
			}
		}()
	}
	workers.Wait()
	return context.Cause(phase)
}
