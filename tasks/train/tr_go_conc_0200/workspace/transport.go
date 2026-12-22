package gelpasses

import "sync"

type Contests struct {
	mu      sync.Mutex
	choices map[ID]Event
	inbox   map[ID]map[Event]bool
}

func (c *Contests) Stage(e Event) error {
	if !e.Valid() {
		return ErrEvent
	}
	id := e.Key()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.inbox == nil {
		c.inbox = map[ID]map[Event]bool{}
		c.choices = map[ID]Event{}
	}
	versions := c.inbox[id]
	if versions == nil {
		versions = map[Event]bool{}
		c.inbox[id] = versions
	}
	if versions[e] {
		delete(c.choices, id)
	}
	versions[e] = true
	return nil
}
func (c *Contests) Choose(e Event) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	id := e.Key()
	if !c.inbox[id][e] {
		return false
	}
	c.choices[id] = e
	return true
}
func (c *Contests) Freeze() *Replica {
	c.mu.Lock()
	defer c.mu.Unlock()
	r := New()
	for id, versions := range c.inbox {
		if chosen, ok := c.choices[id]; ok {
			r.records[id] = chosen
			continue
		}
		if len(versions) == 1 {
			for single := range versions {
				r.records[id] = single
			}
		}
	}
	return r
}
