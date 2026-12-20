package ttlcache

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestHiddenConcurrencyAndExpiry(t *testing.T) {
	c := New()
	var wg sync.WaitGroup
	for g := 0; g < 12; g++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for i := 0; i < 50; i++ {
				k := fmt.Sprintf("k-%d", i%5)
				c.Set(k, fmt.Sprintf("v-%d-%d", id, i), 15*time.Millisecond)
				_, _ = c.Get(k)
				if i%7 == 0 {
					c.Delete(k)
				}
			}
		}(g)
	}
	wg.Wait()

	c.Set("short", "ok", 20*time.Millisecond)
	time.Sleep(35 * time.Millisecond)
	if v, ok := c.Get("short"); ok {
		t.Fatalf("expected expired key to miss, got %q", v)
	}
}
