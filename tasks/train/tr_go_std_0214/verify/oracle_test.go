package muxlabelcopy

import (
	"testing"
)

func TestAdditionalUnicode(t *testing.T) {
	input := "/studio/p/%C3%A9"
	got, err := MuxLabelCopy(input)
	if err != nil {
		t.Fatalf("unicode: valid input rejected: %v", err)
	}
	want := "p|é.proof|é"
	if got != want {
		t.Errorf("unicode mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalExtraPath(t *testing.T) {
	input := "/studio/a/b/c"
	got, err := MuxLabelCopy(input)
	if err == nil {
		t.Fatalf("extra path: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalLiteralPlus(t *testing.T) {
	input := "/studio/a/+"
	got, err := MuxLabelCopy(input)
	if err != nil {
		t.Fatalf("literal plus: valid input rejected: %v", err)
	}
	want := "a|+.proof|+"
	if got != want {
		t.Errorf("literal plus mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
