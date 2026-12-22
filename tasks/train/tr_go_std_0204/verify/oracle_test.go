package activationspans

import (
	"testing"
)

func TestAdditionalReopen(t *testing.T) {
	input := "0 activate X\n1 deactivate X\n1 activate X\n9 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("reopen: valid input rejected: %v", err)
	}
	want := "X#1:0..1,X#1:1..9"
	if got != want {
		t.Errorf("reopen mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalEventAfterEnd(t *testing.T) {
	input := "0 end\n1 activate a"
	got, err := ActivationSpans(input)
	if err == nil {
		t.Fatalf("event after end: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalNoEnd(t *testing.T) {
	input := "3 activate x"
	got, err := ActivationSpans(input)
	if err == nil {
		t.Fatalf("no end: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
