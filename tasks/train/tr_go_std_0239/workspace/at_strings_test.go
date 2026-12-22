package atstrings

import (
	"testing"
)

func TestSpecLiteralDelimiter(t *testing.T) {
	input := "log @a@@b@;"
	got, err := AtStrings(input)
	if err != nil {
		t.Fatalf("literal delimiter: valid input rejected: %v", err)
	}
	want := "[\"a@b\"]"
	if got != want {
		t.Errorf("literal delimiter mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyAndMultiline(t *testing.T) {
	input := "desc @@;\ntext @line\nline@"
	got, err := AtStrings(input)
	if err != nil {
		t.Fatalf("empty and multiline: valid input rejected: %v", err)
	}
	want := "[\"\",\"line\\nline\"]"
	if got != want {
		t.Errorf("empty and multiline mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnfinished(t *testing.T) {
	input := "@ok@ next @oops"
	got, err := AtStrings(input)
	if err == nil {
		t.Fatalf("unfinished: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
