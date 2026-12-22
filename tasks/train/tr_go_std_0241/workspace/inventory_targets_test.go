package inventorytargets

import (
	"testing"
)

func TestSpecDollarInMiddle(t *testing.T) {
	input := "py:func\nrun py:func 1 a$b/#$ Main routine"
	got, err := InventoryTargets(input)
	if err != nil {
		t.Fatalf("dollar in middle: valid input rejected: %v", err)
	}
	want := "Main routine -> a$b/#run"
	if got != want {
		t.Errorf("dollar in middle mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDefaultDisplay(t *testing.T) {
	input := "std:label\nintro std:label -1 intro.html#intro -"
	got, err := InventoryTargets(input)
	if err != nil {
		t.Fatalf("default display: valid input rejected: %v", err)
	}
	want := "intro -> intro.html#intro"
	if got != want {
		t.Errorf("default display mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSkipRole(t *testing.T) {
	input := "x:y\nn a:b -1 page -"
	got, err := InventoryTargets(input)
	if err != nil {
		t.Fatalf("skip role: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("skip role mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMalformedIgnoredRole(t *testing.T) {
	input := "x:y\nn a:b bad page -"
	got, err := InventoryTargets(input)
	if err == nil {
		t.Fatalf("malformed ignored role: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
