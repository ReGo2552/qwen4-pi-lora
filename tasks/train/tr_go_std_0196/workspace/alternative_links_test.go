package alternativelinks

import (
	"testing"
)

func TestSpecLeadingComment(t *testing.T) {
	input := "  # operators\nSHOW"
	got, err := AlternativeLinks(input)
	if err != nil {
		t.Fatalf("leading comment: valid input rejected: %v", err)
	}
	want := "auto:-"
	if got != want {
		t.Errorf("leading comment mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAutoTies(t *testing.T) {
	input := "INSTALL z 2\nINSTALL a 2\nSHOW"
	got, err := AlternativeLinks(input)
	if err != nil {
		t.Fatalf("auto ties: valid input rejected: %v", err)
	}
	want := "auto:a"
	if got != want {
		t.Errorf("auto ties mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecManualUpgrade(t *testing.T) {
	input := "INSTALL x 1 p=A\nPICK x\nINSTALL y 9\nINSTALL x -1 q=B\nSHOW"
	got, err := AlternativeLinks(input)
	if err != nil {
		t.Fatalf("manual upgrade: valid input rejected: %v", err)
	}
	want := "manual:x q=B"
	if got != want {
		t.Errorf("manual upgrade mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRemovedDefault(t *testing.T) {
	input := "INSTALL x -4\nPICK x\nREMOVE x\nSHOW"
	got, err := AlternativeLinks(input)
	if err != nil {
		t.Fatalf("removed default: valid input rejected: %v", err)
	}
	want := "auto:-"
	if got != want {
		t.Errorf("removed default mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoSelection(t *testing.T) {
	input := "PICK p"
	got, err := AlternativeLinks(input)
	if err == nil {
		t.Fatalf("no selection: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecSlaveDuplicate(t *testing.T) {
	input := "INSTALL a 1 c=1 c=2"
	got, err := AlternativeLinks(input)
	if err == nil {
		t.Fatalf("slave duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
