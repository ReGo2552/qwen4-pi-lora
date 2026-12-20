package displaycache

import (
	"sync"
)

type Cache struct {
	mu     sync.Mutex
	values map[string]string
	gens   map[string]uint64
}

func New() *Cache { return &Cache{values: make(map[string]string), gens: make(map[string]uint64)} }
func (c *Cache) Peek(key string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.values[key]
	return v, ok
}
func (c *Cache) Forget(key string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.gens[key]++
	delete(c.values, key)
}
func (c *Cache) Read(key string, build func() string) string {
	c.mu.Lock()
	v, ok := c.values[key]
	g := c.gens[key]
	c.mu.Unlock()
	if ok {
		return v
	}
	v = build()
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.gens[key] >= g {
		c.values[key] = v
	}
	return v
}
