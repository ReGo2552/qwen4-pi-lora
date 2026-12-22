package causetree

import (
	"testing"
)

func TestAdditionalRepeatChild(t *testing.T) {
	input := "C one\nC two"
	got, err := CauseTree(input)
	if err != nil {
		t.Fatalf("repeat child: valid input rejected: %v", err)
	}
	want := "-/one\n-/one"
	if got != want {
		t.Errorf("repeat child mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalGenericChildThenParent(t *testing.T) {
	input := "C NONE\nP halted"
	got, err := CauseTree(input)
	if err != nil {
		t.Fatalf("generic child then parent: valid input rejected: %v", err)
	}
	want := "-/context canceled\nhalted/context canceled"
	if got != want {
		t.Errorf("generic child then parent mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBlank(t *testing.T) {
	input := ""
	got, err := CauseTree(input)
	if err != nil {
		t.Fatalf("blank: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("blank mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
