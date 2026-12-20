package tilebuild

import (
	"context"
	"sync"
)

type Painter func(context.Context, string) (string, error)
type run struct {
	done    chan struct{}
	cancel  context.CancelFunc
	clients int
	value   string
	err     error
}
type Registry struct {
	mu     sync.Mutex
	active map[string]*run
}

func New() *Registry { return &Registry{active: map[string]*run{}} }
func (r *Registry) Subscribers(key string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if x := r.active[key]; x != nil {
		return x.clients
	}
	return 0
}
func (r *Registry) finish(key string, x *run, v string, err error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	x.value, x.err = v, err
	delete(r.active, key)
	x.cancel()
	close(x.done)
}
