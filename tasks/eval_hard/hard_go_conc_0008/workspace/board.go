package cueboard

import "sync"

type Board struct {
	mu   sync.Mutex
	v    map[string]bool
	rev  int
	live map[*Watch]bool
}
type Watch struct {
	b       *Board
	keys    []string
	done    chan struct{}
	at      int
	stopped bool
}

func New() *Board { return &Board{v: map[string]bool{}, live: map[*Watch]bool{}} }
func (b *Board) ready(w *Watch) bool {
	for _, k := range w.keys {
		if !b.v[k] {
			return false
		}
	}
	return true
}
func (b *Board) Arm(keys ...string) *Watch {
	b.mu.Lock()
	defer b.mu.Unlock()
	w := &Watch{b: b, keys: keys, done: make(chan struct{})}
	b.live[w] = false
	return w
}
func (b *Board) Active() int { b.mu.Lock(); defer b.mu.Unlock(); return len(b.live) }
func (b *Board) Apply(changes map[string]bool) int {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.rev++
	for k, v := range changes {
		b.v[k] = v
	}
	for w, prev := range b.live {
		next := b.ready(w)
		if !prev && next {
			w.at = b.rev
			delete(b.live, w)
			close(w.done)
		} else {
			b.live[w] = next
		}
	}
	return b.rev
}
