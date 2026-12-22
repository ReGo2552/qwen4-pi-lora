package tagslices

import (
	"testing"
)

func TestSpecNegativeOnly(t *testing.T) {
	input := "!internal\nx\n// tag::internal[]\nhide\n// end::internal[]\ny"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("negative only: valid input rejected: %v", err)
	}
	want := "x\ny"
	if got != want {
		t.Errorf("negative only mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSameTagTwice(t *testing.T) {
	input := "a\n// tag::a[]\n1\n// tag::a[]\n2\n// end::a[]\n3\n// end::a[]"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("same tag twice: valid input rejected: %v", err)
	}
	want := "1\n2\n3"
	if got != want {
		t.Errorf("same tag twice mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCrossing(t *testing.T) {
	input := "a,b\n// tag::a[]\nx\n// tag::b[]\ny\n// end::a[]\nz\n// end::b[]"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("crossing: valid input rejected: %v", err)
	}
	want := "x\ny\nz"
	if got != want {
		t.Errorf("crossing mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecWhitespaceKept(t *testing.T) {
	input := "\n x  "
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("whitespace kept: valid input rejected: %v", err)
	}
	want := " x  "
	if got != want {
		t.Errorf("whitespace kept mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissingEnd(t *testing.T) {
	input := "a\n// tag::a[]\nx"
	got, err := TagSlices(input)
	if err == nil {
		t.Fatalf("missing end: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecUnsolicitedEnd(t *testing.T) {
	input := "\n// end::a[]"
	got, err := TagSlices(input)
	if err == nil {
		t.Fatalf("unsolicited end: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecSameNameNestedExclusion(t *testing.T) {
	input := "!skip\nkeep\n// tag::skip[]\n// tag::skip[]\nx\n// end::skip[]\ny\n// end::skip[]\nend"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("same-name nested exclusion: valid input rejected: %v", err)
	}
	want := "keep\nend"
	if got != want {
		t.Errorf("same-name nested exclusion mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecClosingAPositiveDoesNotRemoveNegative(t *testing.T) {
	input := "r,!x\n// tag::r[]\na\n// tag::x[]\nb\n// end::r[]\nc\n// end::x[]"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("closing a positive does not remove negative: valid input rejected: %v", err)
	}
	want := "a"
	if got != want {
		t.Errorf("closing a positive does not remove negative mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDifferentTagsWithSamePrefix(t *testing.T) {
	input := "foo\n// tag::foobar[]\nlong\n// end::foobar[]\n// tag::foo[]\nshort\n// end::foo[]"
	got, err := TagSlices(input)
	if err != nil {
		t.Fatalf("different tags with same prefix: valid input rejected: %v", err)
	}
	want := "short"
	if got != want {
		t.Errorf("different tags with same prefix mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
