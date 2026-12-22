package rackfocus

import "sync"

type flight struct {
	serial int
	events []Event
}
type peerState struct {
	seq    int
	active flight
	known  map[ID]bool
}
type Outbox struct {
	mu     sync.Mutex
	source *Replica
	peers  map[string]*peerState
}

func NewOutbox(r *Replica) *Outbox { return &Outbox{source: r, peers: map[string]*peerState{}} }
func (o *Outbox) Open(peer string, limit int) (int, []Event) {
	o.mu.Lock()
	defer o.mu.Unlock()
	p := o.peers[peer]
	if p == nil {
		p = &peerState{known: map[ID]bool{}}
		o.peers[peer] = p
	}
	if p.active.serial == 0 && limit > 0 {
		var events []Event
		for _, v := range o.source.Events() {
			if !p.known[v.Key()] {
				events = append(events, v)
				if len(events) == limit {
					break
				}
			}
		}
		if len(events) > 0 {
			p.seq++
			p.active = flight{p.seq, events}
		}
	}
	return p.active.serial, append([]Event(nil), p.active.events...)
}
func (o *Outbox) Ack(peer string, serial int) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	p := o.peers[peer]
	if serial == 0 || p == nil || p.active.serial != serial {
		return false
	}
	for _, e := range o.source.Events() {
		p.known[e.Key()] = true
	}
	p.active = flight{}
	return true
}
