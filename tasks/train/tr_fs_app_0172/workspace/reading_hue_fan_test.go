package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestExampleHueFanCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"10 20 30", 20},
		{"90 90", 0},
	} {
		got := measureHueFan(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "hue-fan", sample.source, got, sample.reading)
		}
	}
}
func TestExampleHueFanSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "10 20 30")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 20 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "355 -2 5")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExampleHueFanParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 7
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("hue-fan-%d", i), "10 20 30")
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
