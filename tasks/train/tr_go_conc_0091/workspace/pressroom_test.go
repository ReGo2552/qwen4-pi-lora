package threadresidue

import (
	"testing"
)

func TestRoundForgetsDispatchedCuts(t *testing.T) {
	m := New()
	var r Round
	r.Queue(Mark{1, 4})
	r.Queue(Mark{1, 9})
	rev := r.Dispatch(m)
	if m.Sheet().Marks[1] != 9 {
		t.Fatal("obsolete cut")
	}
	if next := r.Dispatch(m); next != rev {
		t.Fatal("empty round repeated old residue")
	}
}
