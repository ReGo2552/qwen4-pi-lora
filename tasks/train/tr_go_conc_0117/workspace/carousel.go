package tilerotation

import "sync"

type Carousel struct {
	mu       sync.Mutex
	slots    [4]int
	occupied [4]bool
}

func (c *Carousel) Place(slot, value int) {
	k := (slot%4 + 4) % 4
	c.mu.Lock()
	defer c.mu.Unlock()
	c.slots[k] = value
	c.occupied[k] = true
}
func (c *Carousel) Rotate(steps int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	var next [4]int
	var used [4]bool
	for k, v := range c.slots {
		j := ((k+steps)%4 + 4) % 4
		next[j] = v
		used[j] = c.occupied[k]
	}
	c.slots = next
	_ = used
}
func (c *Carousel) At(slot int) (int, bool) {
	k := (slot%4 + 4) % 4
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.slots[k], c.occupied[k]
}
