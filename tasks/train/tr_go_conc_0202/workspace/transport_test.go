package collarstyles

import (
	"sync"
	"testing"
)

func TestExchangeConflictIsBilateral(t *testing.T) {
	a, b := New(), New()
	x := Event{No: 1, Writer: 2}
	y := x
	y.Value = 7
	a.Absorb([]Event{x, {No: 2, Writer: 2}})
	b.Absorb([]Event{y, {No: 5, Writer: 1}})
	if e := Exchange(a, b); e != ErrCollision || len(a.Events()) != 2 || len(b.Events()) != 2 {
		t.Fatal("exchange published prefix on conflict")
	}
	c := New()
	var g sync.WaitGroup
	for i := 0; i < 8; i++ {
		g.Add(1)
		go func(k int) {
			defer g.Done()
			if k%2 == 0 {
				_ = Exchange(a, c)
			} else {
				_ = Exchange(c, a)
			}
		}(i)
	}
	g.Wait()
	if len(c.Events()) != 2 {
		t.Fatal("reverse exchanges lost entries")
	}
}
