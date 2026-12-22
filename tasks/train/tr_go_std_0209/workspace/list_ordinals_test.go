package listordinals

import (
	"testing"
)

func TestSpecExplicitZero(t *testing.T) {
	input := "{\"Reversed\":false,\"Start\":0,\"Items\":[{},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("explicit zero: valid input rejected: %v", err)
	}
	want := "0 1"
	if got != want {
		t.Errorf("explicit zero mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOverrideReversed(t *testing.T) {
	input := "{\"Reversed\":true,\"Start\":null,\"Items\":[{},{\"Value\":-1},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("override reversed: valid input rejected: %v", err)
	}
	want := "3 -1 -2"
	if got != want {
		t.Errorf("override reversed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecChildNotCounted(t *testing.T) {
	input := "{\"Reversed\":true,\"Start\":null,\"Items\":[{\"Child\":{\"Reversed\":false,\"Start\":null,\"Items\":[{},{}]}},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("child not counted: valid input rejected: %v", err)
	}
	want := "2 2.1 2.2 1"
	if got != want {
		t.Errorf("child not counted mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmpty(t *testing.T) {
	input := "{\"Reversed\":true,\"Start\":null,\"Items\":[]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNegativeReset(t *testing.T) {
	input := "{\"Reversed\":false,\"Start\":-1,\"Items\":[{},{\"Value\":0},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("negative reset: valid input rejected: %v", err)
	}
	want := "-1 0 1"
	if got != want {
		t.Errorf("negative reset mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadOverride(t *testing.T) {
	input := "{\"Reversed\":true,\"Start\":null,\"Items\":[{\"Value\":2000000}]}"
	got, err := ListOrdinals(input)
	if err == nil {
		t.Fatalf("bad override: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecAbsoluteResetOfInnerCounter(t *testing.T) {
	input := "{\"Reversed\":false,\"Items\":[{\"Value\":9,\"Child\":{\"Reversed\":false,\"Items\":[{\"Value\":-2},{}]}},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("absolute reset of inner counter: valid input rejected: %v", err)
	}
	want := "9 9.-2 9.-1 10"
	if got != want {
		t.Errorf("absolute reset of inner counter mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecChildMustNotChangeOuterSibling(t *testing.T) {
	input := "{\"Reversed\":true,\"Items\":[{\"Child\":{\"Start\":80,\"Items\":[{},{}]}},{}]}"
	got, err := ListOrdinals(input)
	if err != nil {
		t.Fatalf("child must not change outer sibling: valid input rejected: %v", err)
	}
	want := "2 2.80 2.81 1"
	if got != want {
		t.Errorf("child must not change outer sibling mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
