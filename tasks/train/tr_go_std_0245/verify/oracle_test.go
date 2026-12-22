package desktopfields

import (
	"testing"
)

func TestAdditionalEmptyExpansion(t *testing.T) {
	input := "{\"Args\":[\"%i\",\"%F\"]}"
	got, err := DesktopFields(input)
	if err != nil {
		t.Fatalf("empty expansion: valid input rejected: %v", err)
	}
	want := "[]"
	if got != want {
		t.Errorf("empty expansion mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalKeepFirst(t *testing.T) {
	input := "{\"Args\":[\"%f\"],\"Files\":[\"a b\",\"c\"]}"
	got, err := DesktopFields(input)
	if err != nil {
		t.Fatalf("keep first: valid input rejected: %v", err)
	}
	want := "[\"a b\"]"
	if got != want {
		t.Errorf("keep first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnknown(t *testing.T) {
	input := "{\"Args\":[\"%R\"]}"
	got, err := DesktopFields(input)
	if err == nil {
		t.Fatalf("unknown: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
