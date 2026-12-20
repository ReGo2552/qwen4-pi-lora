package rollcall

import (
	"context"
	"errors"
	"sync"
)

var ErrDuplicate = errors.New("already present")

type wave struct {
	done  chan struct{}
	names map[string]bool
}

func nextWave() *wave { return &wave{done: make(chan struct{}), names: make(map[string]bool)} }

type Barrier struct {
	mu    sync.Mutex
	size  int
	round uint64
	w     *wave
}

func New(size int) *Barrier {
	if size < 1 {
		size = 1
	}
	return &Barrier{size: size, w: nextWave()}
}
func (b *Barrier) Round() uint64 { b.mu.Lock(); defer b.mu.Unlock(); return b.round }
func (b *Barrier) Waiting() int  { b.mu.Lock(); defer b.mu.Unlock(); return len(b.w.names) }
func (b *Barrier) Arrive(ctx context.Context, name string) error {
	b.mu.Lock()
	if err := ctx.Err(); err != nil {
		b.mu.Unlock()
		return err
	}
	w := b.w
	if w.names[name] {
		b.mu.Unlock()
		return ErrDuplicate
	}
	w.names[name] = true
	if len(w.names) == b.size {
		b.round++
		b.w = nextWave()
		close(w.done)
	}
	b.mu.Unlock()
	select {
	case <-w.done:
		return nil
	case <-ctx.Done():
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.w != w {
			return nil
		}
		return ctx.Err()
	}
}
