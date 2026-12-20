package ttlcache

import "time"

type item struct {
	val       string
	expiresAt time.Time
}

type Cache struct {
	data map[string]item
}

func New() *Cache {
	return &Cache{data: make(map[string]item)}
}

func (c *Cache) Set(key, val string, ttl time.Duration) {
	if ttl <= 0 {
		delete(c.data, key)
		return
	}
	c.data[key] = item{val: val, expiresAt: time.Now().Add(ttl)}
}

func (c *Cache) Get(key string) (string, bool) {
	it, ok := c.data[key]
	if !ok {
		return "", false
	}
	if time.Now().After(it.expiresAt) {
		delete(c.data, key)
		return "", false
	}
	return it.val, true
}

func (c *Cache) Delete(key string) {
	delete(c.data, key)
}
