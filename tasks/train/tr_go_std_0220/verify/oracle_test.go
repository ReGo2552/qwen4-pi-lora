package repeatcolumns

import (
	"testing"
)

func TestAdditionalInlineFlag(t *testing.T) {
	input := "[\"-column=x\",\"-column=y\"]"
	got, err := RepeatColumns(input)
	if err != nil {
		t.Fatalf("inline flag: valid input rejected: %v", err)
	}
	want := "[\"x\",\"y\"]"
	if got != want {
		t.Errorf("inline flag mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnexpectedFile(t *testing.T) {
	input := "[\"x\"]"
	got, err := RepeatColumns(input)
	if err == nil {
		t.Fatalf("unexpected file: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalExtraRow(t *testing.T) {
	input := "[\"-column\",\"a\\nb\"]"
	got, err := RepeatColumns(input)
	if err == nil {
		t.Fatalf("extra row: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
