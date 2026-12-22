package activationspans

import (
	"testing"
)

func TestSpecSameTick(t *testing.T) {
	input := "2 activate A\n2 deactivate A\n2 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("same tick: valid input rejected: %v", err)
	}
	want := "A#1:2..2"
	if got != want {
		t.Errorf("same tick mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNestedClosure(t *testing.T) {
	input := "1 activate a\n2 activate a\n3 deactivate a\n5 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("nested closure: valid input rejected: %v", err)
	}
	want := "a#1:1..5,a#2:2..3"
	if got != want {
		t.Errorf("nested closure mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInterleavedLines(t *testing.T) {
	input := "1 activate a\n2 activate b\n3 deactivate a\n4 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("interleaved lines: valid input rejected: %v", err)
	}
	want := "a#1:1..3,b#1:2..4"
	if got != want {
		t.Errorf("interleaved lines mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoSpans(t *testing.T) {
	input := "0 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("no spans: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("no spans mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnbalanced(t *testing.T) {
	input := "2 deactivate a\n6 end"
	got, err := ActivationSpans(input)
	if err == nil {
		t.Fatalf("unbalanced: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBackward(t *testing.T) {
	input := "7 activate a\n4 end"
	got, err := ActivationSpans(input)
	if err == nil {
		t.Fatalf("backward: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecIndependentClosuresWithEqualTimestamp(t *testing.T) {
	input := "0 activate Q\n0 activate Q\n0 activate R\n0 deactivate Q\n1 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("independent closures with equal timestamp: valid input rejected: %v", err)
	}
	want := "Q#1:0..1,Q#2:0..0,R#1:0..1"
	if got != want {
		t.Errorf("independent closures with equal timestamp mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissingLifelineNeverSynthesizesPriorActivation(t *testing.T) {
	input := "0 activate A\n1 deactivate B\n2 end"
	got, err := ActivationSpans(input)
	if err == nil {
		t.Fatalf("missing lifeline never synthesizes prior activation: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecThirdNestedBarSurvivesTwoEarlyDeactivations(t *testing.T) {
	input := "1 activate a\n2 activate a\n3 activate a\n4 deactivate a\n5 deactivate a\n8 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("third nested bar survives two early deactivations: valid input rejected: %v", err)
	}
	want := "a#1:1..8,a#2:2..5,a#3:3..4"
	if got != want {
		t.Errorf("third nested bar survives two early deactivations mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecIdleSectionBeforeFirstCall(t *testing.T) {
	input := "710 activate reader\n801 end"
	got, err := ActivationSpans(input)
	if err != nil {
		t.Fatalf("idle section before first call: valid input rejected: %v", err)
	}
	want := "reader#1:710..801"
	if got != want {
		t.Errorf("idle section before first call mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
