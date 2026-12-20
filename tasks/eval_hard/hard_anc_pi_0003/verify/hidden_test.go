package racks_test

import (
	"bytes"
	r "example.local/hard_anc_pi_0003"
	"reflect"
	"testing"
)

func line(f, to, k string, n int) r.Leg { return r.Leg{From: f, To: to, Item: k, Units: n} }
func initial(t *testing.T) *r.Ledger {
	t.Helper()
	l, err := r.New([]r.Rack{{ID: "a", Label: "Amber", Capacity: 3, Stock: map[string]int{"x": 3}}, {ID: "b", Label: "Blue", Capacity: 3, Stock: map[string]int{"y": 3}}, {ID: "c", Label: "Clear", Capacity: 4, Stock: map[string]int{}}, {ID: "d", Label: "Dull", Capacity: 6, Stock: map[string]int{}}})
	if err != nil {
		t.Fatal(err)
	}
	return l
}
func snap(t *testing.T, l *r.Ledger) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := l.Save(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestEndBalancesNotSequentialCapacity(t *testing.T) {
	for _, flipped := range []bool{false, true} {
		l := initial(t)
		before := l.Racks()
		b := r.Ticket{ID: "swap", Legs: []r.Leg{line("a", "b", "x", 3), line("b", "a", "y", 3)}}
		if flipped {
			b.Legs[0], b.Legs[1] = b.Legs[1], b.Legs[0]
		}
		want, err := l.Preview(b)
		if err != nil || !reflect.DeepEqual(before, l.Racks()) || l.Cursor() != 0 {
			t.Fatal("preview not atomic", err)
		}
		if err = l.Apply(b); err != nil || !reflect.DeepEqual(want, l.Racks()) {
			t.Fatal(err, l.Racks())
		}
		if !reflect.DeepEqual(want[0].Stock, map[string]int{"y": 3}) || !reflect.DeepEqual(want[1].Stock, map[string]int{"x": 3}) {
			t.Fatal(want)
		}
		if _, err = l.Undo(); err != nil || !reflect.DeepEqual(before, l.Racks()) {
			t.Fatal("undo not whole ticket", err)
		}
		if _, err = l.Redo(); err != nil || !reflect.DeepEqual(want, l.Racks()) {
			t.Fatal("redo", err)
		}
	}
}
func TestForwardedFlowAndBranch(t *testing.T) {
	l := initial(t)
	x := r.Ticket{ID: "forward", Legs: []r.Leg{line("c", "d", "x", 2), line("a", "c", "x", 2)}}
	if err := l.Apply(x); err != nil {
		t.Fatal("incoming units settle same ticket", err)
	}
	kick := r.Ticket{ID: "last", Legs: []r.Leg{line("d", "c", "x", 1)}}
	if err := l.Apply(kick); err != nil {
		t.Fatal(err)
	}
	l.Undo()
	before := snap(t, l)
	if err := l.Apply(r.Ticket{ID: "bad", Legs: []r.Leg{line("d", "c", "x", 1), line("d", "b", "x", 99)}}); err == nil || !bytes.Equal(before, snap(t, l)) {
		t.Fatal("invalid branch destroyed redo")
	}
	if err := l.Apply(r.Ticket{ID: "last", Legs: []r.Leg{line("d", "a", "x", 2)}}); err != nil {
		t.Fatal("discarded redo-only ID should be reusable", err)
	}
	if l.Cursor() != 2 || len(l.History()) != 2 {
		t.Fatal(l.Cursor(), l.History())
	}
	if _, err := l.Redo(); err == nil {
		t.Fatal("discarded branch survives")
	}
	if err := l.VerifyTotals(); err != nil {
		t.Fatal(err)
	}
}
func TestSerializedTailAndDefensiveCopies(t *testing.T) {
	l := initial(t)
	leg := []r.Leg{line("a", "c", "x", 1)}
	if err := l.Apply(r.Ticket{ID: "i", Legs: leg}); err != nil {
		t.Fatal(err)
	}
	leg[0].Units = 99
	hh := l.History()
	hh[0].Legs[0].From = "oops"
	if l.History()[0].Legs[0] != line("a", "c", "x", 1) {
		t.Fatal("journal aliases caller memory")
	}
	l.Move("ii", line("a", "d", "x", 1))
	l.Seek(1)
	buf := snap(t, l)
	n, err := r.Load(bytes.NewReader(buf))
	if err != nil || n.Cursor() != 1 || !reflect.DeepEqual(n.Racks(), l.Racks()) || !bytes.Equal(snap(t, n), buf) {
		t.Fatal("restore cursor/tail", err)
	}
	if _, err = n.Redo(); err != nil {
		t.Fatal(err)
	}
	bad := bytes.Replace(buf, []byte(`"id": "ii"`), []byte(`"id": "i"`), 1)
	if _, err := r.Load(bytes.NewReader(bad)); err == nil {
		t.Fatal("invalid inactive suffix accepted")
	}
}
func TestAtomicInvalidAndLegacyMove(t *testing.T) {
	l := initial(t)
	if err := l.Move("one", line("a", "d", "x", 1)); err != nil {
		t.Fatal(err)
	}
	for _, xs := range [][]r.Leg{{}, {line("q", "d", "x", 1)}, {line("a", "a", "x", 1)}, {line("a", "d", "x", 0)}, {line("a", "d", "x", 1), line("b", "a", "y", 10)}} {
		before := snap(t, l)
		if err := l.Apply(r.Ticket{ID: "bad", Legs: xs}); err == nil || !bytes.Equal(before, snap(t, l)) {
			t.Fatal("accepted invalid ticket", xs)
		}
	}
	if err := l.Move("one", line("a", "d", "x", 1)); err == nil {
		t.Fatal("duplicate active ID accepted")
	}
}
