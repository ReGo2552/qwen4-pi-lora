package scalakeypitch

import (
	"testing"
)

func TestExtraRatioStep(t *testing.T) {
	input := "#KEY 4\n! comment\nWorkshop\n3\n5/4\n3/2\n2/1"
	got, err := ScalaKeyPitch(input)
	if err != nil {
		t.Fatalf("ratio step: %v", err)
	}
	const expected = "1586.314"
	if got != expected {
		t.Errorf("ratio step: got %q; want %q", got, expected)
	}
}

func TestExtraTwoPeriodsDown(t *testing.T) {
	input := "#KEY -4\n! comment\nWorkshop\n2\n100.0\n300.0"
	got, err := ScalaKeyPitch(input)
	if err != nil {
		t.Fatalf("two periods down: %v", err)
	}
	const expected = "-600.000"
	if got != expected {
		t.Errorf("two periods down: got %q; want %q", got, expected)
	}
}

func TestExtraZeroDivisor(t *testing.T) {
	input := "#KEY 0\n! comment\nWorkshop\n1\n1/0"
	got, err := ScalaKeyPitch(input)
	if err == nil {
		t.Fatalf("invalid zero divisor: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraRepeated(t *testing.T) {
	input := "#KEY 3\n! comment\nWorkshop\n2\n2/1\n1200.0"
	got, err := ScalaKeyPitch(input)
	if err == nil {
		t.Fatalf("invalid repeated: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
