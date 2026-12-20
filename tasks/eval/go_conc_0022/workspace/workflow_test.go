package sequencegate

import (
	"slices"
	"testing"
)

type photoSession struct {
	g       *Gate
	printed []string
}

func startSession(n int) *photoSession { return &photoSession{g: New(n)} }
func (s *photoSession) scan(n int, title string) {
	for _, r := range s.g.Submit(Receipt{Seq: n, Text: title}) {
		s.printed = append(s.printed, r.Text)
	}
}
func TestPhotofinishingRun(t *testing.T) {
	shift := startSession(101)
	packets := []Receipt{{104, "gate"}, {102, "lake"}, {101, "museum"}, {105, "market"}, {103, "forest"}}
	for _, packet := range packets {
		shift.scan(packet.Seq, packet.Text)
	}
	if want := []string{"museum", "lake", "forest", "gate", "market"}; !slices.Equal(shift.printed, want) {
		t.Fatalf("album: %v", shift.printed)
	}
	if shift.g.Next() != 106 {
		t.Fatal(shift.g.Next())
	}
}
func TestPendingPicturesDoNotCrossSessions(t *testing.T) {
	a, b := startSession(1), startSession(1)
	a.scan(2, "a2")
	b.scan(2, "b2")
	if len(a.printed) != 0 || len(b.printed) != 0 {
		t.Fatal("printed before cover")
	}
	b.scan(1, "b1")
	if !slices.Equal(b.printed, []string{"b1", "b2"}) || len(a.printed) != 0 {
		t.Fatal(a.printed, b.printed)
	}
	a.scan(1, "a1")
	if !slices.Equal(a.printed, []string{"a1", "a2"}) {
		t.Fatal(a.printed)
	}
}
