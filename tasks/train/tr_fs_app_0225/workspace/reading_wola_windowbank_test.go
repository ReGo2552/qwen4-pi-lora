package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestExampleOverlapWindowsCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"2 / 1 2 1 2 / 2 1 2 1", 0},
		{"1 / -2 1 / 4 2", 0},
		{"2 / 4 1 / 0 7", 7},
	} {
		got := measureOverlapWindows(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "overlap-windows", sample.source, got, sample.reading)
		}
	}
}
func TestExampleOverlapWindowsSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "2 / 1 2 1 2 / 2 1 2 1")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 0 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "3 / 1 2 / 2 3")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExampleOverlapWindowsParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 10
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("overlap-windows-%d", i), "2 / 1 2 1 2 / 2 1 2 1")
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
