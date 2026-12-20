package deskleases

import (
	"sync"
)

type Token struct {
	Room, Owner string
	Revision    uint64
}
type Office struct {
	mu    sync.Mutex
	next  uint64
	rooms map[string]Token
}

func New() *Office { return &Office{rooms: make(map[string]Token)} }
func (o *Office) Claim(room, owner string) Token {
	o.mu.Lock()
	defer o.mu.Unlock()
	o.next++
	token := Token{room, owner, o.next}
	o.rooms[room] = token
	return token
}
func (o *Office) Release(t Token) bool {
	o.mu.Lock()
	defer o.mu.Unlock()
	current, ok := o.rooms[t.Room]
	if !ok || current.Owner != t.Owner {
		return false
	}
	delete(o.rooms, t.Room)
	return true
}
func (o *Office) Owner(room string) (string, bool) {
	o.mu.Lock()
	defer o.mu.Unlock()
	t, ok := o.rooms[room]
	return t.Owner, ok
}
