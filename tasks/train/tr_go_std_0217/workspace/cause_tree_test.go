package causetree

import (
	"testing"
)

func TestSpecParentFirst(t *testing.T) {
	input := "P closed\nC late"
	got, err := CauseTree(input)
	if err != nil {
		t.Fatalf("parent first: valid input rejected: %v", err)
	}
	want := "closed/closed\nclosed/closed"
	if got != want {
		t.Errorf("parent first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecChildFirst(t *testing.T) {
	input := "C done\nP stop"
	got, err := CauseTree(input)
	if err != nil {
		t.Fatalf("child first: valid input rejected: %v", err)
	}
	want := "-/done\nstop/done"
	if got != want {
		t.Errorf("child first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecGeneric(t *testing.T) {
	input := "P NONE"
	got, err := CauseTree(input)
	if err != nil {
		t.Fatalf("generic: valid input rejected: %v", err)
	}
	want := "context canceled/context canceled"
	if got != want {
		t.Errorf("generic mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnknownOp(t *testing.T) {
	input := "G x"
	got, err := CauseTree(input)
	if err == nil {
		t.Fatalf("unknown op: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
