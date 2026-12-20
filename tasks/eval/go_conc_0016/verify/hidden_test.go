package printmeter

import (
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
)

func TestAccountForAllStations(t *testing.T) {
	m := New()
	m.Add("wide", 5)
	m.Add("slim", 11)
	if n := m.Take("wide"); n != 5 {
		t.Fatal(n)
	}
	if m.Peek("slim") != 11 || m.Total() != 11 {
		t.Fatalf("taking one press erased another: %d", m.Total())
	}
}
func TestProducersAndDrains(t *testing.T) {
	m := New()
	var out atomic.Int64
	var g sync.WaitGroup
	start := make(chan struct{})
	for k := 0; k < 8; k++ {
		g.Add(1)
		go func(k int) {
			defer g.Done()
			<-start
			key := strconv.Itoa(k % 2)
			for j := 1; j <= 60; j++ {
				m.Add(key, 1)
				if j%3 == 0 {
					out.Add(m.Take(key))
				}
			}
		}(k)
	}
	close(start)
	g.Wait()
	out.Add(m.Take("0") + m.Take("1"))
	if out.Load() != 8*60 || m.Total() != 0 {
		t.Fatalf("accounted for %d", out.Load())
	}
}
