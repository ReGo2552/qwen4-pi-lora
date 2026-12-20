package quietdesk

import (
	"sort"
	"sync"
	"time"
)

type Card struct{ Key, Text string }
type entry struct {
	card Card
	due  time.Time
}
type Desk struct {
	mu      sync.Mutex
	delay   time.Duration
	waiting map[string]entry
}

func New(delay time.Duration) *Desk { return &Desk{delay: delay, waiting: make(map[string]entry)} }
func (d *Desk) Change(at time.Time, key, text string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	due := at.Add(d.delay)
	if old, ok := d.waiting[key]; ok {
		due = old.due
	}
	d.waiting[key] = entry{Card{key, text}, due}
}
func (d *Desk) Due(at time.Time) []Card {
	d.mu.Lock()
	defer d.mu.Unlock()
	var out []Card
	for k, e := range d.waiting {
		if !at.Before(e.due) {
			out = append(out, e.card)
			delete(d.waiting, k)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}
func (d *Desk) Pending() int { d.mu.Lock(); defer d.mu.Unlock(); return len(d.waiting) }
