package firingband

import (
	"context"
	"sync"
)

type Cones struct {
	mu      sync.Mutex
	online  map[int]int
	changed chan struct{}
}

func NewCones() *Cones { return &Cones{online: make(map[int]int), changed: make(chan struct{})} }
func (c *Cones) Post(probe int, hold int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.online[len(c.online)] = hold
	close(c.changed)
	c.changed = make(chan struct{})
}
func (c *Cones) Witness(ctx context.Context, min int) (int, error) {
	for {
		c.mu.Lock()
		counts := map[int]int{}
		best := 0
		for _, n := range c.online {
			counts[n]++
			if n >= min && counts[n] >= 2 && n > best {
				best = n
			}
		}
		changed := c.changed
		c.mu.Unlock()
		if e := ctx.Err(); e != nil {
			return 0, e
		}
		if best > 0 {
			return best, nil
		}
		select {
		case <-ctx.Done():
			return 0, ctx.Err()
		case <-changed:
		}
	}
}
