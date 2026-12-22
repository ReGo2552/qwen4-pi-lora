package casesections

import (
	"testing"
)

func TestAdditionalNegative(t *testing.T) {
	input := "IF -1 no ELSE ok END"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("negative: valid input rejected: %v", err)
	}
	want := "ok"
	if got != want {
		t.Errorf("negative mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNothing(t *testing.T) {
	input := "IF 8 z OR a END trailing"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("nothing: valid input rejected: %v", err)
	}
	want := "trailing"
	if got != want {
		t.Errorf("nothing mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOrOutside(t *testing.T) {
	input := "x OR y"
	got, err := CaseSections(input)
	if err == nil {
		t.Fatalf("or outside: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalNoSelector(t *testing.T) {
	input := "IF"
	got, err := CaseSections(input)
	if err == nil {
		t.Fatalf("no selector: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
