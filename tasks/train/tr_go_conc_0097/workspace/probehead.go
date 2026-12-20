package pressharmonic

import "sync"

type Probes struct {
	mu    sync.Mutex
	armed bool
	last  uint64
}

func (p *Probes) Pulse(m *Mount, k int, send func(Reading)) bool {
	r, ok := m.Try(k)
	if !ok {
		return false
	}
	p.mu.Lock()
	if p.armed && p.last == r.Revision {
		p.mu.Unlock()
		return false
	}
	p.mu.Unlock()
	send(r)
	p.mu.Lock()
	p.armed = true
	p.last = r.Revision
	p.mu.Unlock()
	return true
}
