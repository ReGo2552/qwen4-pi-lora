package ttlmenu

import (
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestSimultaneousExpiry(t *testing.T) {
	var tick atomic.Int64
	m := NewMenu(10*time.Nanosecond, func() time.Time { return time.Unix(0, tick.Load()) })
	m.Put("a", "A")
	m.Put("b", "B")
	tick.Store(1)
	m.Put("c", "C")
	tick.Store(10)
	if _, ok := m.Get("a"); ok {
		t.Error("entry alive exactly at expiry")
	}
	if v := m.Keys(); !slices.Equal(v, []string{"c"}) {
		t.Fatal(v)
	}
	var erased atomic.Int32
	var wg sync.WaitGroup
	for range 16 {
		wg.Add(1)
		go func() { defer wg.Done(); erased.Add(int32(m.Prune())) }()
	}
	wg.Wait()
	if erased.Load() != 2 || m.Prune() != 0 {
		t.Fatal("pruning not exact", erased.Load())
	}
}
func TestZeroTTL(t *testing.T) {
	m := NewMenu(0, func() time.Time { return time.Unix(4, 0) })
	m.Put("a", "v")
	if _, ok := m.Get("a"); ok {
		t.Fatal("zero TTL should never be visible")
	}
}
