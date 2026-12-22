package dscpageindex

import (
	"testing"
)

func TestAdditionalDeferredEmpty(t *testing.T) {
	input := "%%Pages: (atend)\n%%Trailer\n%%Pages: 0"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("deferred empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("deferred empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInnerCount(t *testing.T) {
	input := "%%Pages: 0\n%%BeginDocument: p\n%%Pages: 2\n%%EndDocument"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("inner count: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("inner count mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingCount(t *testing.T) {
	input := "%%Pages: (atend)"
	got, err := DscPageIndex(input)
	if err == nil {
		t.Fatalf("missing count: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
