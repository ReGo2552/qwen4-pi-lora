package savepointstack

import (
	"strings"
	"testing"
)

func TestAdditionalShadow(t *testing.T) {
	input := "SAVE X\nPUT t x\nSAVE x\nPUT t y\nBACK X\nRELEASE x\nBACK x"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("shadow: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("shadow mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDroppedInner(t *testing.T) {
	input := "SAVE a\nSAVE b\nBACK a\nBACK b"
	got, err := SavepointStack(input)
	if err == nil {
		t.Fatalf("dropped inner: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalReleased(t *testing.T) {
	input := "SAVE a\nRELEASE a\nBACK a"
	got, err := SavepointStack(input)
	if err == nil {
		t.Fatalf("released: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}

func TestDiagnosticKeepsEqualsInValues(t *testing.T) {
	inv := Inventory{Findings: []FileFinding{{Relative: "a", Kind: "ok", Output: "x=p=1,z=old"}, {Relative: "b", Kind: "ok", Output: "x=p=2"}, {Relative: "c", Kind: "rejected"}}}
	keys, e := inv.CompareKeys("a", "b")
	if e != nil || strings.Join(keys, ",") != "x,z" {
		t.Fatalf("%q %v", keys, e)
	}
	if _, e := inv.CompareKeys("c", "b"); e == nil {
		t.Error("refused journals must not compare")
	}
}
