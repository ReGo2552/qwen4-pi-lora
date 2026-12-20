package punchloop

import "sync"

// Punch supplies a single-use take. Editing tools may continue to arm takes while a printer is busy.
type Punch struct {
	mu   sync.Mutex
	seq  uint64
	take map[int]uint64
}

func (p *Punch) Arm(track int) uint64 {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.take == nil {
		p.take = map[int]uint64{}
	}
	p.seq++
	p.take[track] = p.seq
	return p.seq
}
func (p *Punch) Copy(track int, pass uint64, deliver func()) bool {
	p.mu.Lock()
	n, ok := p.take[track]
	if !ok || n != pass {
		p.mu.Unlock()
		return false
	}
	p.mu.Unlock()
	deliver()
	p.mu.Lock()
	delete(p.take, track)
	p.mu.Unlock()
	return true
}
