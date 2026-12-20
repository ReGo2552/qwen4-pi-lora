package ttlcache

import (
	"testing"
	"time"
)

func TestBasicSetGet(t *testing.T) {
	c := New()
	c.Set("a", "1", time.Second)
	v, ok := c.Get("a")
	if !ok || v != "1" {
		t.Fatalf("got (%q, %v), want (1, true)", v, ok)
	}
}
