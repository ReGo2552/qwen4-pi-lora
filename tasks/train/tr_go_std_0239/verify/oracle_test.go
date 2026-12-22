package atstrings

import (
	"testing"
)

func TestAdditionalOnlyDelimiter(t *testing.T) {
	input := "@@@@"
	got, err := AtStrings(input)
	if err != nil {
		t.Fatalf("only delimiter: valid input rejected: %v", err)
	}
	want := "[\"@\"]"
	if got != want {
		t.Errorf("only delimiter mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNoLiterals(t *testing.T) {
	input := "head 2.1;"
	got, err := AtStrings(input)
	if err != nil {
		t.Fatalf("no literals: valid input rejected: %v", err)
	}
	want := "[]"
	if got != want {
		t.Errorf("no literals mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDoubledAtEnd(t *testing.T) {
	input := "@x@@"
	got, err := AtStrings(input)
	if err == nil {
		t.Fatalf("doubled at end: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
