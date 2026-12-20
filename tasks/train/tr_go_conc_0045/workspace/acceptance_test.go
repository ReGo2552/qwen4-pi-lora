package tagbasket

import (
	"slices"
	"sync"
	"testing"
)

func tickets(rows []Piece) []int {
	r := make([]int, 0, len(rows))
	for _, v := range rows {
		r = append(r, v.Ticket)
	}
	return r
}
func TestAcceptanceExample(t *testing.T) {
	m := new(Basket)
	for _, v := range []int{3, 1, 3, 2, 1} {
		m.Post(v)
	}
	got := tickets(m.Collect(3))
	rest := tickets(m.Pending())
	if !slices.Equal(got, []int{1, 2, 3}) || !slices.Equal(rest, []int{4, 5}) {
		t.Fatalf("claimed=%v rest=%v", got, rest)
	}
}
func TestPreserveInvalidRequests(t *testing.T) {
	var m Basket
	m.Post(9)
	for _, n := range []int{0, -1} {
		if b := m.Collect(n); len(b) != 0 {
			t.Fatalf("invalid size %d took %v", n, b)
		}
		if x := m.Pending(); len(x) != 1 || x[0].Ticket != 1 {
			t.Fatalf("lost request on invalid size")
		}
	}
}
func TestTicketsAcrossProducers(t *testing.T) {
	var m Basket
	var wg sync.WaitGroup
	begin := make(chan struct{})
	for i := 1; i <= 16; i++ {
		wg.Add(1)
		go func(v int) { defer wg.Done(); <-begin; m.Post(v) }(i)
	}
	close(begin)
	wg.Wait()
	rows := m.Pending()
	if len(rows) != 16 {
		t.Fatalf("got %d entries", len(rows))
	}
	for i, row := range rows {
		if row.Ticket != i+1 {
			t.Fatalf("ticket %d at index %d", row.Ticket, i)
		}
	}
	rows[0].Label = 77
	if m.Pending()[0].Label == 77 {
		t.Fatal("mutable queue escaped")
	}
}
