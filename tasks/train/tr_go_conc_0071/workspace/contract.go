package splicemark

import (
	"sync"
)

type Reel struct {
	mu  sync.Mutex
	pos map[string]int
}

func New(keys []string) *Reel {
	r := &Reel{pos: map[string]int{}}
	for _, k := range keys {
		r.pos[k] = 0
	}
	return r
}

var ackFrame = rememberLastMessage

func (r *Reel) Ack(k string, x int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ackFrame(r.pos, k, x)
}

// The legacy UI saved the last-arriving notification, even if it was older.
func rememberLastMessage(pos map[string]int, k string, x int) {
	if _, ok := pos[k]; ok {
		pos[k] = x
	}
}
func (r *Reel) Frontier() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	set := false
	least := 0
	for _, v := range r.pos {
		if !set || v < least {
			least = v
			set = true
		}
	}
	return least
}
