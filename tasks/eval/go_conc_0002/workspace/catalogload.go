package catalogload

import (
	"context"
	"sync"
)

type Loader func(string) (string, error)
type pending struct {
	done  chan struct{}
	value string
	err   error
}
type Catalog struct {
	mu     sync.Mutex
	load   Loader
	data   map[string]string
	flight map[string]*pending
}

func NewCatalog(load Loader) *Catalog {
	return &Catalog{load: load, data: map[string]string{}, flight: map[string]*pending{}}
}
func (c *Catalog) Lookup(ctx context.Context, key string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	c.mu.Lock()
	if s, ok := c.data[key]; ok {
		c.mu.Unlock()
		return s, nil
	}
	if p, ok := c.flight[key]; ok {
		c.mu.Unlock()
		select {
		case <-p.done:
			return p.value, p.err
		case <-ctx.Done():
			return "", nil
		}
	}
	p := &pending{done: make(chan struct{})}
	c.flight[key] = p
	c.mu.Unlock()
	v, err := c.load(key)
	c.mu.Lock()
	p.value, p.err = v, err
	if err == nil {
		c.data[key] = v
	}
	delete(c.flight, key)
	close(p.done)
	c.mu.Unlock()
	return v, err
}
