package edition

import (
	"context"
	"testing"
)

type display struct {
	revision int
	text     string
}

func readDisplay(e *Edition) display { n, s := e.Current(); return display{n, s} }
func TestIndependentEditionHistories(t *testing.T) {
	a := NewEdition("preview")
	b := NewEdition("published")
	before := readDisplay(b)
	revisions := []string{"Working", "working", "working", "", "final draft"}
	for i, text := range revisions {
		n := a.Replace(text)
		got := readDisplay(a)
		if got.revision != i+1 || got.revision != n || got.text != text {
			t.Errorf("draft %d: %+v", i, got)
		}
		if w := readDisplay(b); w != before {
			t.Errorf("unrelated edition changed: %+v", w)
		}
	}
}
func TestLateDisplayStartsAtCurrentRevision(t *testing.T) {
	edition := NewEdition("slot")
	edition.Replace("rain")
	edition.Replace("sun")
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	n, caption, e := edition.WaitAfter(ctx, 0)
	if e != nil || n != 2 || caption != "sun" {
		t.Fatal(n, caption, e)
	}
	edition.Replace("snow")
	next := readDisplay(edition)
	if next.revision != 3 || next.text != "snow" {
		t.Fatal(next)
	}
}
