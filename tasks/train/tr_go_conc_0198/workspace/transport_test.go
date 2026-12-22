package rackfocus

import "testing"

func TestAckDoesNotEatBackfill(t *testing.T) {
	r := New()
	a, b := Event{Writer: 1, No: 5, Beat: 20}, Event{Writer: 1, No: 3, Beat: 7}
	_ = r.Absorb([]Event{a})
	o := NewOutbox(r)
	s, first := o.Open("left", 5)
	_ = r.Absorb([]Event{b})
	if len(first) != 1 {
		t.Fatal(first)
	}
	first[0] = Event{}
	s2, again := o.Open("left", 1)
	if s != s2 || len(again) != 1 || again[0] != a {
		t.Fatal("mutable/inconsistent flight")
	}
	if !o.Ack("left", s) || o.Ack("left", s) {
		t.Fatal("duplicate acknowledgment")
	}
	_, next := o.Open("left", 8)
	_, other := o.Open("right", 8)
	if len(next) != 1 || next[0] != b || len(other) != 2 {
		t.Fatalf("lost delayed events or conflated peers: %v / %v", next, other)
	}
}
