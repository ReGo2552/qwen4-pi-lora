package dialarea

import (
	"errors"
	"slices"
	"sync"
	"testing"
)

func TestCollisionCannotCommitAnyPrefix(t *testing.T) {
	r := New()
	base := Event{1, 1, 1, 1, 0, 9}
	if e := r.Absorb([]Event{base}); e != nil {
		t.Fatal(e)
	}
	different := base
	different.Value = 7
	a := Event{2, 1, 3, 2, 1, 4}
	b := a
	b.Kind = 3
	for _, packet := range [][]Event{{a, different}, {different, a}, {a, b}, {base, a, b}} {
		if err := r.Absorb(packet); !errors.Is(err, ErrCollision) {
			t.Fatalf("accepted conflicting packet: %v", packet)
		}
		if len(r.Events()) != 1 {
			t.Fatal("saw partial transaction")
		}
	}
	if e := r.Absorb([]Event{a, base, a}); e != nil || len(r.Events()) != 2 {
		t.Fatal("duplicate idempotence lost", e)
	}
}
func TestMalformedTailRejectsWholePacket(t *testing.T) {
	for _, bad := range []Event{{Writer: -1, No: 1}, {Writer: 8, No: 1}, {No: 0}, {No: 1, Beat: 1000}, {No: 1, Beat: -1}, {No: 1, Lane: 4}, {No: 1, Kind: 4}, {No: 1, Value: 16}} {
		r := New()
		z := Event{Writer: 1, No: 3, Value: 8}
		if e := r.Absorb([]Event{z, bad}); e != ErrEvent || len(r.Events()) != 0 {
			t.Fatalf("malformed record %+v changed store: %v", bad, e)
		}
	}
}
func TestLookupAfterSnapshotEdits(t *testing.T) {
	r := New()
	e := Event{Writer: 1, No: 7, Beat: 4, Lane: 1}
	r.Absorb([]Event{e})
	s := r.Events()
	s[0].Lane = 3
	got, ok := r.Lookup(e.Key())
	if !ok || got != e {
		t.Fatal("caller mutated the authoritative event")
	}
	if _, ok = r.Lookup(ID{3, 7}); ok {
		t.Fatal("sequence numbers are local to the writer")
	}
}
func TestSimultaneousIdempotentImports(t *testing.T) {
	r := New()
	var group sync.WaitGroup
	errch := make(chan error, 16)
	for i := 0; i < 16; i++ {
		group.Add(1)
		go func(pass int) {
			defer group.Done()
			var items []Event
			for n := 1; n <= 12; n++ {
				items = append(items, Event{Writer: n % 4, No: n, Beat: 12 - n, Lane: n % 4, Kind: n % 4, Value: n})
			}
			if pass%2 == 1 {
				slices.Reverse(items)
			}
			errch <- r.Absorb(items)
			_ = r.Report()
			_ = r.Events()
		}(i)
	}
	group.Wait()
	close(errch)
	for e := range errch {
		if e != nil {
			t.Fatal(e)
		}
	}
	got := r.Events()
	if len(got) != 12 {
		t.Fatalf("duplicates became new events: %v", got)
	}
	for j := 1; j < len(got); j++ {
		if got[j-1].Beat > got[j].Beat {
			t.Fatal("events not sorted")
		}
	}
}
func TestNoMixedPacketVisible(t *testing.T) {
	r := New()
	stop := make(chan struct{})
	ready := make(chan struct{})
	done := make(chan bool, 1)
	go func() {
		close(ready)
		for {
			select {
			case <-stop:
				done <- true
				return
			default:
				if n := len(r.Events()); n%3 != 0 {
					done <- false
					return
				}
			}
		}
	}()
	<-ready
	for k := 1; k < 40; k++ {
		if e := r.Absorb([]Event{{0, k, k, 1, 0, 0}, {1, k, k, 2, 1, 0}, {2, k, k, 3, 2, 0}}); e != nil {
			t.Fatal(e)
		}
	}
	close(stop)
	if !<-done {
		t.Fatal("reader observed a fractional three-event packet")
	}
}

func TestSaturationBeforeTailScan(t *testing.T) {
	r := New()
	_ = r.Absorb([]Event{{Writer: 1, No: 1, Beat: 1, Lane: 0, Kind: 0, Value: 12}, {Writer: 1, No: 2, Beat: 2, Lane: 0, Kind: 2, Value: 9}, {Writer: 1, No: 3, Beat: 3, Lane: 0, Kind: 3}})
	if got := r.Report()[0]; got != 27 {
		t.Fatalf("saturated interval area got %d want 27", got)
	}
}
