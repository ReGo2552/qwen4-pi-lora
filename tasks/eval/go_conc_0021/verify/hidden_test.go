package printjobs

import (
	"strconv"
	"sync"
	"testing"
)

func TestEditedPriorityKeepsPlace(t *testing.T) {
	q := New()
	q.Offer("z-first", 0)
	q.Offer("a-second", 3)
	q.Offer("z-first", 3)
	if q.Len() != 2 {
		t.Fatal("duplicate id")
	}
	v, _ := q.Next()
	if v != (Job{"z-first", 3}) {
		t.Fatalf("update moved queued job to the tail: %v", v)
	}
	if !q.Cancel("a-second") || q.Cancel("a-second") {
		t.Fatal("cancellation")
	}
}
func TestCancelledIDArrivesAnew(t *testing.T) {
	q := New()
	q.Offer("c", 1)
	q.Offer("b", 1)
	q.Cancel("c")
	q.Offer("c", 1)
	first, _ := q.Next()
	last, _ := q.Next()
	if first.ID != "b" || last.ID != "c" {
		t.Fatal(first, last)
	}
}
func TestCoalesceConcurrentOffers(t *testing.T) {
	q := New()
	var g sync.WaitGroup
	for i := 0; i < 20; i++ {
		g.Add(1)
		go func(i int) { defer g.Done(); q.Offer(strconv.Itoa(i%4), i) }(i)
	}
	g.Wait()
	if q.Len() != 4 {
		t.Fatal(q.Len())
	}
}
