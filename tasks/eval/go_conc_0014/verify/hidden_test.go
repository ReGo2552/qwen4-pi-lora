package quietdesk

import (
	"slices"
	"sync"
	"testing"
	"time"
)

func TestEditsExtendOnlyOwnDeadline(t *testing.T) {
	at := time.Unix(200, 0)
	d := New(10 * time.Second)
	d.Change(at, "b", "old")
	d.Change(at, "a", "stable")
	d.Change(at.Add(9*time.Second), "b", "updated")
	got := d.Due(at.Add(10 * time.Second))
	if !slices.Equal(got, []Card{{"a", "stable"}}) || d.Pending() != 1 {
		t.Fatalf("released before quiet interval: %v", got)
	}
	if len(d.Due(at.Add(18*time.Second))) != 0 {
		t.Fatal("early again")
	}
	if got := d.Due(at.Add(19 * time.Second)); !slices.Equal(got, []Card{{"b", "updated"}}) {
		t.Fatal(got)
	}
}
func TestParallelCards(t *testing.T) {
	d := New(0)
	at := time.Unix(0, 0)
	var wg sync.WaitGroup
	for _, k := range []string{"c", "z", "a"} {
		wg.Add(1)
		go func(k string) { defer wg.Done(); d.Change(at, k, k) }(k)
	}
	wg.Wait()
	if got := d.Due(at); !slices.Equal(got, []Card{{"a", "a"}, {"c", "c"}, {"z", "z"}}) {
		t.Fatal(got)
	}
}
