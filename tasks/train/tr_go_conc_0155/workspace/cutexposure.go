package waxguard

import (
	"context"
	"sort"
	"sync"
)

type ExposureInbox struct {
	mu      sync.Mutex
	pending map[string]Raster
}

func (b *ExposureInbox) Put(id string, f Raster) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.pending == nil {
		b.pending = map[string]Raster{}
	}
	b.pending[id] = f.cloned()
}
func (b *ExposureInbox) CutExposure(ctx context.Context, hook OnTile) (map[string]Raster, error) {
	b.mu.Lock()
	images := b.pending
	b.pending = map[string]Raster{}
	b.mu.Unlock()
	ids := make([]string, 0, len(images))
	for id := range images {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	out := map[string]Raster{}
	for _, id := range ids {
		pic, e := Develop(ctx, images[id], 1, 2, hook)
		if e != nil {
			b.mu.Lock()
			for name, old := range images {
				b.pending[name] = old
			}
			b.mu.Unlock()
			return nil, e
		}
		out[id] = pic
	}
	return out, nil
}
