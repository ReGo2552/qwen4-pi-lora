package draftpage

import (
	"strconv"
	"testing"
)

func TestNoPartialConflict(t *testing.T) {
	p := New("a", "A")
	wanted, ok := p.Commit(1, "b", "B")
	if !ok {
		t.Fatal("first")
	}
	conflict, ok := p.Commit(1, "z", "Z")
	if ok || conflict != wanted || p.Read() != wanted {
		t.Fatalf("stale edit changed page: %v", p.Read())
	}
}
func TestOneWinningPair(t *testing.T) {
	p := New("zero", "zero")
	type outcome struct {
		r  Draft
		ok bool
	}
	ch := make(chan outcome, 10)
	start := make(chan struct{})
	for i := 0; i < 10; i++ {
		go func(i int) { <-start; s := strconv.Itoa(i); r, ok := p.Commit(1, s, s); ch <- outcome{r, ok} }(i)
	}
	close(start)
	var winner Draft
	wins := 0
	for i := 0; i < 10; i++ {
		o := <-ch
		if o.ok {
			winner = o.r
			wins++
		}
	}
	if wins != 1 || p.Read() != winner {
		t.Fatal(wins, winner, p.Read())
	}
}
