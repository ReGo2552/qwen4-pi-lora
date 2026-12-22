package lanternprism

import (
	"context"
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestWithdrawalAndObserverLifetimes(t *testing.T) {
	d := Open(Levels{1, 2, 3, 4, 5, 6})
	q := Command{0, 1, 1, 0, false}
	ticket := d.Offer(q)
	stale, stop := context.WithCancel(context.Background())
	stop()
	if _, e := ticket.Wait(stale); !errors.Is(e, context.Canceled) {
		t.Fatal("cancelled observer", e)
	}
	if !slices.Equal(d.Pending(), []uint64{ticket.ID()}) {
		t.Fatal("local observation withdrew the ticket")
	}
	ch := make(chan error, 4)
	for k := 0; k < 4; k++ {
		go func() { _, e := ticket.Wait(context.Background()); ch <- e }()
	}
	if !d.Withdraw(ticket.ID()) || d.Withdraw(ticket.ID()) {
		t.Fatal("withdraw must be one shot")
	}
	for k := 0; k < 4; k++ {
		if e := <-ch; e != ErrWithdrawn {
			t.Fatalf("observer %d: %v", k, e)
		}
	}
	if len(d.Pending()) != 0 || d.View() != (Levels{1, 2, 3, 4, 5, 6}) {
		t.Fatal("withdraw touched state")
	}
}
func TestConcurrentTicketsHaveOneOwner(t *testing.T) {
	d := Open(Levels{5, 0, 9, 3, 0, 8})
	var writers sync.WaitGroup
	ids := make(chan uint64, 40)
	for k := 0; k < 40; k++ {
		writers.Add(1)
		go func(i int) {
			defer writers.Done()
			tt := d.Offer(Command{i % 6, (i + 1) % 6, 1 + i%4, i % 3, i%4 == 0})
			ids <- tt.ID()
		}(k)
	}
	writers.Wait()
	close(ids)
	seen := map[uint64]bool{}
	for id := range ids {
		if seen[id] || id == 0 {
			t.Fatal("ticket collision", id)
		}
		seen[id] = true
	}
	var pulses sync.WaitGroup
	got := make(chan []uint64, 20)
	for n := 0; n < 20; n++ {
		pulses.Add(1)
		go func() { defer pulses.Done(); got <- d.Pulse() }()
	}
	pulses.Wait()
	close(got)
	for batch := range got {
		for _, id := range batch {
			if !seen[id] {
				t.Fatalf("double completion %d", id)
			}
			delete(seen, id)
		}
	}
	for _, id := range d.Pending() {
		if !seen[id] {
			t.Fatalf("served ticket retained %d", id)
		}
		delete(seen, id)
	}
	if len(seen) != 0 {
		t.Fatalf("lost active tickets %v", seen)
	}
}
func TestBadCommandNeverGetsATicket(t *testing.T) {
	d := Open(Levels{})
	for _, q := range []Command{{-1, 2, 1, 0, false}, {0, 7, 1, 0, false}, {0, 1, 0, 0, false}, {0, 1, 9, 0, false}, {0, 1, 1, -1, false}, {0, 1, 1, 3, false}} {
		if d.Offer(q) != nil {
			t.Errorf("accepted %+v", q)
		}
	}
	t1 := d.Offer(Command{0, 0, 1, 0, true})
	if t1 == nil || t1.ID() != 1 {
		t.Fatal("rejected work consumed a sequence number")
	}
	vals := d.Pending()
	vals[0] = 42
	if d.Pending()[0] != 1 {
		t.Fatal("mutable pending view")
	}
}
