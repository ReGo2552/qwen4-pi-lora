package casesections

import (
	"testing"
)

func TestSpecIndentedComment(t *testing.T) {
	input := "pre\n  % IF broken\npost"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("indented comment: valid input rejected: %v", err)
	}
	want := "pre post"
	if got != want {
		t.Errorf("indented comment mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInactiveNestedCase(t *testing.T) {
	input := "IF 1 hidden IF 0 leak END OR yes END"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("inactive nested case: valid input rejected: %v", err)
	}
	want := "yes"
	if got != want {
		t.Errorf("inactive nested case mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFallback(t *testing.T) {
	input := "IF 5 z OR a ELSE other END"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("fallback: valid input rejected: %v", err)
	}
	want := "other"
	if got != want {
		t.Errorf("fallback mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNestedSelected(t *testing.T) {
	input := "IF 0 start IF 1 x OR y END stop END"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("nested selected: valid input rejected: %v", err)
	}
	want := "start y stop"
	if got != want {
		t.Errorf("nested selected mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnmatchedInactive(t *testing.T) {
	input := "IF 0 chosen OR IF 1 invalid END"
	got, err := CaseSections(input)
	if err == nil {
		t.Fatalf("unmatched inactive: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecOrAfterElse(t *testing.T) {
	input := "IF 3 z ELSE a OR z END"
	got, err := CaseSections(input)
	if err == nil {
		t.Fatalf("or after else: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecInactiveNestedElseMayNotLeak(t *testing.T) {
	input := "IF 1 IF 9 a ELSE nested END OR selected END tail"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("inactive nested else may not leak: valid input rejected: %v", err)
	}
	want := "selected tail"
	if got != want {
		t.Errorf("inactive nested else may not leak mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCaseArmNumberingAcrossNestedAlternatives(t *testing.T) {
	input := "IF 2 first OR IF 0 discarded OR more END OR yes ELSE fallback END"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("case arm numbering across nested alternatives: valid input rejected: %v", err)
	}
	want := "yes"
	if got != want {
		t.Errorf("case arm numbering across nested alternatives mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCommentCannotSupplyMissingCloser(t *testing.T) {
	input := "IF 0 start\n   % END\n"
	got, err := CaseSections(input)
	if err == nil {
		t.Fatalf("comment cannot supply missing closer: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecEmptyExplicitAlternativeSuppressesFallback(t *testing.T) {
	input := "A IF 1 x OR ELSE no END B"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("empty explicit alternative suppresses fallback: valid input rejected: %v", err)
	}
	want := "A B"
	if got != want {
		t.Errorf("empty explicit alternative suppresses fallback mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNegativeNestedSelectionInActiveParent(t *testing.T) {
	input := "IF 0 a IF -2 x ELSE y END z END"
	got, err := CaseSections(input)
	if err != nil {
		t.Fatalf("negative nested selection in active parent: valid input rejected: %v", err)
	}
	want := "a y z"
	if got != want {
		t.Errorf("negative nested selection in active parent mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecElseFollowedByASecondElse(t *testing.T) {
	input := "IF 7 a ELSE b ELSE c END"
	got, err := CaseSections(input)
	if err == nil {
		t.Fatalf("else followed by a second else: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
