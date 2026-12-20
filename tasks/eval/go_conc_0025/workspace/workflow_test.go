package pairtable

import (
	"reflect"
	"testing"
)

type shipment struct {
	source, destination string
	boxes               int
}

func applySchedule(tally *Table, moves []shipment) (accepted int) {
	for _, m := range moves {
		if tally.Move(m.source, m.destination, m.boxes) {
			accepted++
		}
	}
	return accepted
}
func TestOneDeliveryRound(t *testing.T) {
	m := New(map[string]int{"central": 12})
	list := []shipment{{"central", "cafe", 4}, {"central", "library", 3}, {"central", "garden", 10}, {"central", "annex", 5}}
	if n := applySchedule(m, list); n != 3 {
		t.Fatal("unexpected shipment count", n)
	}
	want := map[string]int{"central": 0, "cafe": 4, "library": 3, "annex": 5}
	if got := m.Snapshot(); !reflect.DeepEqual(got, want) {
		t.Fatal(got)
	}
}
func TestInvalidShipmentsDoNotCreateStock(t *testing.T) {
	m := New(nil)
	for _, s := range []shipment{{"empty", "full", 1}, {"c", "c", 1}, {"a", "b", -1}, {"a", "b", 0}} {
		if m.Move(s.source, s.destination, s.boxes) {
			t.Errorf("accepted %+v", s)
		}
	}
	if n := len(m.Snapshot()); n != 0 {
		t.Fatalf("phantom locations: %d", n)
	}
}
func TestDeliverySnapshotIsEditablePaperwork(t *testing.T) {
	a := New(map[string]int{"dock": 10})
	v := a.Snapshot()
	v["dock"] = 0
	v["gate"] = 7
	if a.At("dock") != 10 || a.At("gate") != 0 {
		t.Fatal(a.Snapshot())
	}
}
