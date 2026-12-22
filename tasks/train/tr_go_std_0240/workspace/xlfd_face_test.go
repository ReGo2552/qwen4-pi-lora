package xlfdface

import (
	"testing"
)

func TestSpecBlankStyle(t *testing.T) {
	input := "-misc-fixed-medium-r-normal--13-125-75-75-c-70-iso10646-1"
	got, err := XlfdFace(input)
	if err != nil {
		t.Fatalf("blank style: valid input rejected: %v", err)
	}
	want := "fixed|medium|13|12.5|iso10646-1"
	if got != want {
		t.Errorf("blank style mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecStyleFilled(t *testing.T) {
	input := "-a-Book-bold-i-wide-body-18-180-96-96-p-0-font-2"
	got, err := XlfdFace(input)
	if err != nil {
		t.Fatalf("style filled: valid input rejected: %v", err)
	}
	want := "Book|bold|18|18.0|font-2"
	if got != want {
		t.Errorf("style filled mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAlias(t *testing.T) {
	input := "fixed"
	got, err := XlfdFace(input)
	if err == nil {
		t.Fatalf("alias: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
