package printmeter

import (
	"testing"
)

type reading struct {
	press string
	units int64
}

func applyReadings(m *Meter, items []reading) {
	for _, r := range items {
		m.Add(r.press, r.units)
	}
}
func TestShiftReconciliation(t *testing.T) {
	ledger := New()
	first := []reading{{"east", 20}, {"west", 8}, {"east", 3}, {"west", 0}, {"east", -2}}
	applyReadings(ledger, first)
	if ledger.Total() != 31 || ledger.Peek("east") != 23 || ledger.Peek("west") != 8 {
		t.Fatalf("before close: total %d", ledger.Total())
	}
	// This workflow reconciles one press at a time; it does not depend on map order.
	for _, check := range []struct {
		press string
		want  int64
	}{{"east", 23}, {"north", 0}} {
		if ledger.Peek(check.press) != check.want {
			t.Fatal(check.press)
		}
	}
}
func TestIndividualCounterLongShift(t *testing.T) {
	m := New()
	var running int64
	for _, boxes := range [][]int64{{1, 2, 3}, {}, {5, -1, 7}, {9, 0, 2}} {
		var next int64
		for _, n := range boxes {
			m.Add("proof", n)
			if n > 0 {
				next += n
			}
		}
		if n := m.Take("proof"); n != next {
			t.Errorf("shift %v: got %d want %d", boxes, n, next)
		}
		running += next
		if m.Total() != 0 || m.Peek("proof") != 0 {
			t.Fatal("reset after shift")
		}
	}
	if running != 29 {
		t.Fatal(running)
	}
}
