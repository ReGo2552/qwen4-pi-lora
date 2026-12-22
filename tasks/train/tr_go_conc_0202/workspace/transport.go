package collarstyles

import "sync"

var exchanges sync.Mutex

func Exchange(left, right *Replica) error {
	if left == right {
		return nil
	}
	exchanges.Lock()
	defer exchanges.Unlock()
	left.mu.Lock()
	defer left.mu.Unlock()
	right.mu.Lock()
	defer right.mu.Unlock()
	for key, e := range left.records {
		if peer, ok := right.records[key]; ok && e.Key() != peer.Key() {
			return ErrCollision
		}
	}
	for key, e := range right.records {
		left.records[key] = e
	}
	for key, e := range left.records {
		right.records[key] = e
	}
	return nil
}
