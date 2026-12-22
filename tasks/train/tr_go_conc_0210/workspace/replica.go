package echofoil

import "sync"

type Replica struct {
	mu      sync.RWMutex
	records map[ID]Event
}

func New() *Replica { return &Replica{records: map[ID]Event{}} }

// Absorb validates the entire packet before releasing any event to readers.
func (r *Replica) Absorb(packet []Event) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	fresh := make(map[ID]Event, len(packet))
	for _, e := range packet {
		if !e.Valid() {
			return ErrEvent
		}
		key := e.Key()
		if seen, ok := fresh[key]; ok && seen != e {
			return ErrCollision
		}
		if seen, ok := r.records[key]; ok && seen != e {
			return ErrCollision
		}
		fresh[key] = e
	}
	for id, e := range fresh {
		r.records[id] = e
	}
	return nil
}
func (r *Replica) Lookup(k ID) (Event, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.records[k]
	return e, ok
}
func (r *Replica) Events() []Event {
	r.mu.RLock()
	all := make([]Event, 0, len(r.records))
	for _, e := range r.records {
		if e.Value != 0 {
			all = append(all, e)
		}
	}
	r.mu.RUnlock()
	chronological(all)
	return all
}
func (r *Replica) Report() Summary { return project(r.Events()) }
