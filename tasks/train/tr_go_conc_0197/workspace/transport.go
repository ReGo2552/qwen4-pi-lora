package overdubspan

import "sync"

type waiting struct {
	e    Event
	need ID
}
type DependencyInbox struct {
	mu      sync.Mutex
	r       *Replica
	pending map[ID]waiting
}

func NewInbox() *DependencyInbox            { return &DependencyInbox{r: New(), pending: map[ID]waiting{}} }
func (b *DependencyInbox) Reader() *Replica { return b.r }
func (b *DependencyInbox) Stamp(e Event, need ID) error {
	if !e.Valid() {
		return ErrEvent
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	id := e.Key()
	if p, ok := b.pending[id]; ok && (p.e != e || p.need != need) {
		return ErrCollision
	}
	b.pending[id] = waiting{e, need}
	for {
		changed := false
		for k, p := range b.pending {
			_, ok := b.r.Lookup(p.need)
			if p.need.No == 0 || !ok {
				if err := b.r.Absorb([]Event{p.e}); err != nil {
					return err
				}
				delete(b.pending, k)
				changed = true
			}
		}
		if !changed {
			break
		}
	}
	return nil
}
