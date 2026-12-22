package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestExampleEclipseClockCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"10 4 7 0 11", 5},
		{"12 0 8 2 20", 0},
	} {
		got := measureEclipseClock(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "eclipse-clock", sample.source, got, sample.reading)
		}
	}
}
func TestExampleEclipseClockSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "10 4 7 0 11")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 5 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "8 2 0 1 15")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExampleEclipseClockParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 10
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("eclipse-clock-%d", i), "10 4 7 0 11")
			_ = s.Snapshot()
		}(k)
	}
	wg.Wait()
	snap := s.Snapshot()
	if snap.Version != total || len(snap.Rows) != total {
		t.Fatalf("lost capture: version %d rows %d", snap.Version, len(snap.Rows))
	}
	tickets := map[int]bool{}
	for _, row := range snap.Rows {
		if tickets[row.Ticket] {
			t.Fatal("reused ticket")
		}
		tickets[row.Ticket] = true
	}
}
