package reviewlog

import (
	"fmt"
	"slices"
	"testing"
)

func TestEditorialReadback(t *testing.T) {
	// Empty shutdown is also the normal path when every review was vetoed.
	for _, cap := range []int{-1, 0, 3} {
		r := New(cap)
		if e := r.Close(); len(e) != 0 {
			t.Errorf("empty queue cap=%d: %v", cap, e)
		}
		if r.Append("late") || len(r.Close()) != 0 {
			t.Errorf("editor wrote after close cap=%d", cap)
		}
	}
}
func TestFrontDeskLedger(t *testing.T) {
	type proof struct {
		owner    string
		pages    int
		approved bool
	}
	slips := []proof{{"sam", 1, true}, {"day", 3, false}, {"rae", 0, true}}
	journal := New(2)
	for _, p := range slips {
		if !p.approved || p.pages == 0 {
			continue
		}
		label := fmt.Sprintf("%s:%d", p.owner, p.pages)
		if !journal.Append(label) {
			t.Fatal("valid review rejected", label)
		}
	}
	got := journal.Close()
	if !slices.Equal(got, []string{"sam:1"}) {
		t.Fatal(got)
	}
	got[0] = "other edition"
	if !slices.Equal(journal.Close(), []string{"sam:1"}) {
		t.Fatal("reader changed ledger")
	}
}
