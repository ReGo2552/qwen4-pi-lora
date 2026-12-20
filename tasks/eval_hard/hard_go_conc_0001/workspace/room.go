package pressroom

import (
	"errors"
	"sync"
)

var ErrWeight = errors.New("weight must be positive")

type Snapshot struct{ Limit, Used, Waiting int }
type Room struct {
	mu          sync.Mutex
	limit, used int
	queue       []*request
}
type request struct {
	weight  int
	ready   chan struct{}
	granted bool
}
type Permit struct {
	r      *Room
	weight int
	once   sync.Once
}

func New(limit int) *Room { return &Room{limit: max(0, limit)} }
func (r *Room) Stats() Snapshot {
	r.mu.Lock()
	defer r.mu.Unlock()
	return Snapshot{r.limit, r.used, len(r.queue)}
}
func (r *Room) Resize(limit int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.limit = max(r.used, limit)
	r.pump()
}
func (p *Permit) Release() {
	p.once.Do(func() { p.r.mu.Lock(); defer p.r.mu.Unlock(); p.r.used -= p.weight; p.r.pump() })
}
