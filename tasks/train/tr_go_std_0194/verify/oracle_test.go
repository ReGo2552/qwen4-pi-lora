package tagslices

import (
	"testing"
)

func TestAdditionalExcludedIntersection(t *testing.T) {
	input := "a,!b\n// tag::a[]\na\n// tag::b[]\nb\n// end::b[]\nc\n// end::a[]"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("excluded intersection: valid input rejected: %v", err)
	}
	want := "a\nc"
	if got != want {
		t.Errorf("excluded intersection mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadSelector(t *testing.T) {
	input := "a,!\nx"
	got, err := TagSlices(input)
	if err == nil {
		t.Fatalf("bad selector: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalInertText(t *testing.T) {
	input := "foo\nunselected"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("inert text: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("inert text mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
