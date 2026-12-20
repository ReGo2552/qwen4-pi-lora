package newsdesk

import (
	"sync"
)

type Desk struct {
	mu   sync.Mutex
	next int
	subs map[int]chan string
}

func New() *Desk { return &Desk{subs: make(map[int]chan string)} }
func (d *Desk) Follow(size int) (int, <-chan string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	if size < 0 {
		size = 0
	}
	d.next++
	c := make(chan string, size)
	d.subs[d.next] = c
	return d.next, c
}
func (d *Desk) Post(note string) int {
	d.mu.Lock()
	defer d.mu.Unlock()
	sent := 0
	for _, out := range d.subs {
		select {
		case out <- note:
			sent++
		default:
		}
	}
	return sent
}
func (d *Desk) Unfollow(id int) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	ch, ok := d.subs[id]
	if !ok {
		return false
	}
	clear(d.subs)
	close(ch)
	return true
}
