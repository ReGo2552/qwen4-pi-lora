package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestExampleSeeingWidthCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"8 9 10 16 11 8", 1},
		{"8 8 8", 0},
	} {
		got := measureSeeingWidth(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "seeing-width", sample.source, got, sample.reading)
		}
	}
}
func TestExampleSeeingWidthSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "8 9 10 16 11 8")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 1 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "0 10 5 0 8 0")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExampleSeeingWidthParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 8
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("seeing-width-%d", i), "8 9 10 16 11 8")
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
