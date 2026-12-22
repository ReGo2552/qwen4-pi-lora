package dscpageindex

import (
	"testing"
)

func TestSpecDeferred(t *testing.T) {
	input := "%%Pages: (atend)\n%%Page: (Title page) 1\n%%Trailer\n%%Pages: 1"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("deferred: valid input rejected: %v", err)
	}
	want := "Title page"
	if got != want {
		t.Errorf("deferred mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecIncludedDocument(t *testing.T) {
	input := "%%Pages: 1\n%%BeginDocument: a\n%%BeginDocument: b\n%%EndDocument\n%%Page: hidden 2\n%%EndDocument\n%%Page: book 1"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("included document: valid input rejected: %v", err)
	}
	want := "book"
	if got != want {
		t.Errorf("included document mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmpty(t *testing.T) {
	input := "%%Pages: 0"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTwoLabels(t *testing.T) {
	input := "%%Pages: 2\n%%Page: i 1\n%%Page: (ii v) 2"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("two labels: valid input rejected: %v", err)
	}
	want := "i|ii v"
	if got != want {
		t.Errorf("two labels mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadOrdinal(t *testing.T) {
	input := "%%Pages: 1\n%%Page: A 2"
	got, err := DscPageIndex(input)
	if err == nil {
		t.Fatalf("bad ordinal: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecUnclosed(t *testing.T) {
	input := "%%Pages: 0\n%%BeginDocument: child"
	got, err := DscPageIndex(input)
	if err == nil {
		t.Fatalf("unclosed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNestedTrailerCannotEndOuterPageDeclarations(t *testing.T) {
	input := "%%Pages: 2\n%%Page: front 1\n%%BeginDocument: inner\n%%Trailer\n%%Pages: 17\n%%EndDocument\n%%Page: (fold out) 2"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("nested trailer cannot end outer page declarations: valid input rejected: %v", err)
	}
	want := "front|fold out"
	if got != want {
		t.Errorf("nested trailer cannot end outer page declarations mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDeferredMismatchReportedEvenForEmptyTrailer(t *testing.T) {
	input := "%%Pages: (atend)\n%%Page: cover 1\n%%Trailer\n%%Pages: 0"
	got, err := DscPageIndex(input)
	if err == nil {
		t.Fatalf("deferred mismatch reported even for empty trailer: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecCommentedOutKeywordIsNotAPage(t *testing.T) {
	input := "%%Pages: 1\n% %%Page: no 1\n%%Page: (Page 1) 1"
	got, err := DscPageIndex(input)
	if err != nil {
		t.Fatalf("commented out keyword is not a page: valid input rejected: %v", err)
	}
	want := "Page 1"
	if got != want {
		t.Errorf("commented out keyword is not a page mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
