package stampwinner

import (
	"context"
	"sync"
)

type Stamp struct {
	once  sync.Once
	done  chan struct{}
	value int
}

func New() *Stamp { return &Stamp{done: make(chan struct{})} }
func (s *Stamp) Wait(ctx context.Context) (int, error) {
	select {
	case <-s.done:
		return s.value, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}
