package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestExampleStageMergeCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"P:80 Q:20 P:80 ltp", 20},
		{"ltp Q:0 P:9 Q:6", 6},
	} {
		got := measureStageMerge(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "stage-merge", sample.source, got, sample.reading)
		}
	}
}
func TestExampleStageMergeSnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "P:80 Q:20 P:80 ltp")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 20 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "P:40 Q:80 P:10 htp")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExampleStageMergeParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 6
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("stage-merge-%d", i), "P:80 Q:20 P:80 ltp")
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
