package maskrebuild

import (
	"context"
	"sync"
)

type MaskDesk struct {
	mu         sync.RWMutex
	generation uint64
	guide      []int
}

func (d *MaskDesk) Replace(values []int) uint64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.guide = append([]int(nil), values...)
	d.generation++
	return d.generation
}
func (d *MaskDesk) Reconstruct(ctx context.Context, r Raster, ticks, lanes int, hook OnTile) (Raster, uint64, error) {
	d.mu.RLock()
	v := d.generation
	r.Guide = append([]int(nil), d.guide...)
	d.mu.RUnlock()
	out, err := Develop(ctx, r, ticks, lanes, hook)
	d.mu.RLock()
	v = d.generation
	d.mu.RUnlock()
	return out, v, err
}
