package main

import (
	"fmt"
	"sync"
	"testing"
)

func TestExampleProofLatencyCases(t *testing.T) {
	for _, sample := range []struct {
		source  string
		reading int
	}{
		{"revise:x:4 pass:x:9", 0},
		{"open:a:1 open:b:3 pass:b:6 pass:a:8", 10},
	} {
		got := measureProofLatency(sample.source)
		if got != sample.reading {
			t.Errorf("%s input %q: reading %d, want %d", "proof-latency", sample.source, got, sample.reading)
		}
	}
}
func TestExampleProofLatencySnapshotOwnership(t *testing.T) {
	s := newStore()
	empty := s.Snapshot()
	if empty.Version != 0 || len(empty.Rows) != 0 {
		t.Fatal("unopened journal not empty")
	}
	first := s.Capture("sample", "revise:x:4 pass:x:9")
	if len(first.Rows) != 1 || first.Rows[0].Amount != 0 {
		t.Fatalf("capture: %+v", first)
	}
	first.Rows[0].Label = "modified by view"
	again := s.Snapshot()
	if again.Rows[0].Label != "sample" {
		t.Fatal("snapshot aliases the live store")
	}
	ignored := s.Capture("  ", "open:z:1 revise:z:4 pass:z:9 pass:z:11")
	if ignored.Version != again.Version {
		t.Fatal("blank labels must have no effect")
	}
}
func TestExampleProofLatencyParallel(t *testing.T) {
	s := newStore()
	var wg sync.WaitGroup
	const total = 9
	for k := 0; k < total; k++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			s.Capture(fmt.Sprintf("proof-latency-%d", i), "revise:x:4 pass:x:9")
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
