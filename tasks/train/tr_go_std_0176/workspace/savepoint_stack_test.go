package savepointstack

import (
	"testing"
)

func TestSpecCaseFold(t *testing.T) {
	input := "PUT A 0\nSAVE Hot\nPUT A 1\nBACK hOT"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("case fold: valid input rejected: %v", err)
	}
	want := "A=0"
	if got != want {
		t.Errorf("case fold mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRepeatBack(t *testing.T) {
	input := "SAVE x\nPUT k a\nBACK x\nPUT m b\nBACK x"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("repeat back: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("repeat back mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecReleaseKeepsState(t *testing.T) {
	input := "SAVE a\nPUT k V\nRELEASE a"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("release keeps state: valid input rejected: %v", err)
	}
	want := "k=V"
	if got != want {
		t.Errorf("release keeps state mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrderOfKeys(t *testing.T) {
	input := "PUT z 2 # check\nPUT A 1"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("order of keys: valid input rejected: %v", err)
	}
	want := "A=1,z=2"
	if got != want {
		t.Errorf("order of keys mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissingMark(t *testing.T) {
	input := "PUT a 1\nBACK z"
	got, err := SavepointStack(input)
	if err == nil {
		t.Fatalf("missing mark: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBadCommand(t *testing.T) {
	input := "PUT only"
	got, err := SavepointStack(input)
	if err == nil {
		t.Fatalf("bad command: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecReleaseShadowDoesNotUndoCurrentValue(t *testing.T) {
	input := "PUT a 1\nSAVE base\nPUT a 2\nSAVE base\nPUT a 3\nRELEASE base\nBACK base"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("release shadow does not undo current value: valid input rejected: %v", err)
	}
	want := "a=1"
	if got != want {
		t.Errorf("release shadow does not undo current value mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUndoingKeyCreationLeavesSiblingUntouched(t *testing.T) {
	input := "PUT keep yes\nSAVE root\nPUT tmp 1\nPUT keep no\nBACK root\nPUT new 2"
	got, err := SavepointStack(input)
	if err != nil {
		t.Fatalf("undoing key creation leaves sibling untouched: valid input rejected: %v", err)
	}
	want := "keep=yes,new=2"
	if got != want {
		t.Errorf("undoing key creation leaves sibling untouched mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecReleaseDiscardsYoungerName(t *testing.T) {
	input := "SAVE low\nSAVE high\nRELEASE low\nRELEASE high"
	got, err := SavepointStack(input)
	if err == nil {
		t.Fatalf("release discards younger name: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
