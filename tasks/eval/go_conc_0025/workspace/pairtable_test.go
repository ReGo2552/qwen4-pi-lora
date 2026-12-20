package pairtable

import (
	"testing"
)

func TestMove(t *testing.T) {
	m := New(map[string]int{"a": 3})
	if m.Move("a", "a", 2) || m.Move("a", "b", 7) || !m.Move("a", "b", 2) {
		t.Fatal("invalid decisions")
	}
	if m.At("a") != 1 || m.At("b") != 2 {
		t.Fatal(m.Snapshot())
	}
}
