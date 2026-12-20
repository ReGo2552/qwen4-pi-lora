package booth

import (
	"context"
	"sync"
)

type Floor struct{ tokens chan struct{} }
type Pass struct {
	floor *Floor
	once  sync.Once
}

func NewFloor(count int) *Floor {
	if count < 1 {
		count = 1
	}
	return &Floor{tokens: make(chan struct{}, count)}
}
func (f *Floor) Busy() int { return len(f.tokens) }
func (f *Floor) Enter(ctx context.Context) (*Pass, error) {
	if e := ctx.Err(); e != nil {
		return nil, e
	}
	select {
	case f.tokens <- struct{}{}:
		return &Pass{floor: f}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
func (p *Pass) Leave() {
	select {
	case <-p.floor.tokens:
	default:
	}
}
