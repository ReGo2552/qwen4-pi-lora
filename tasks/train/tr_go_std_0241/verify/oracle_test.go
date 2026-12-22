package inventorytargets

import (
	"testing"
)

func TestAdditionalDoubleTrailingDollar(t *testing.T) {
	input := "py:mod\nm py:mod 0 x$$ -"
	got, err := InventoryTargets(input)
	if err != nil {
		t.Fatalf("double trailing dollar: valid input rejected: %v", err)
	}
	want := "m -> x$m"
	if got != want {
		t.Errorf("double trailing dollar mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnchangedMiddle(t *testing.T) {
	input := "p:q\nn p:q +1 a$b x"
	got, err := InventoryTargets(input)
	if err != nil {
		t.Fatalf("unchanged middle: valid input rejected: %v", err)
	}
	want := "x -> a$b"
	if got != want {
		t.Errorf("unchanged middle mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingDisplay(t *testing.T) {
	input := "p:q\nn p:q 0 x"
	got, err := InventoryTargets(input)
	if err == nil {
		t.Fatalf("missing display: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
