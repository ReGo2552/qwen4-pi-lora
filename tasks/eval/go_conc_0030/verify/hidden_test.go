package walkshelf

import (
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"
)

func TestVisitorEditingShelf(t *testing.T) {
	s := New()
	s.Put("c", "Cookbook")
	s.Put("a", "Atlas")
	got := make(chan []Entry, 1)
	go func() {
		var entries []Entry
		s.Walk(func(e Entry) bool {
			entries = append(entries, e)
			if e.ID == "a" {
				s.Remove("c")
				s.Put("b", "Birds")
			}
			return true
		})
		got <- entries
	}()
	select {
	case entries := <-got:
		if !slices.Equal(entries, []Entry{{"a", "Atlas"}, {"c", "Cookbook"}}) {
			t.Fatalf("not a snapshot: %v", entries)
		}
	case <-time.After(850 * time.Millisecond):
		t.Fatal("visitor is called with shelf lock held")
	}
	var later []string
	s.Walk(func(e Entry) bool { later = append(later, e.ID); return true })
	if !slices.Equal(later, []string{"a", "b"}) {
		t.Fatal(later)
	}
}
func TestParallelLookups(t *testing.T) {
	s := New()
	var g sync.WaitGroup
	for j := 0; j < 20; j++ {
		g.Add(1)
		go func(i int) {
			defer g.Done()
			k := strconv.Itoa(i)
			s.Put(k, k)
			s.Walk(func(e Entry) bool { return true })
			if v, ok := s.Lookup(k); !ok || v != k {
				t.Error(k)
			}
		}(j)
	}
	g.Wait()
}
