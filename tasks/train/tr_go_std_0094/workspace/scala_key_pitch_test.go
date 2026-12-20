package scalakeypitch

import (
	"testing"
)

func TestRegularBelowTonic(t *testing.T) {
	input := "#KEY -1\n! comment\nWorkshop\n2\n3/2\n2"
	got, err := ScalaKeyPitch(input)
	if err != nil {
		t.Fatalf("below tonic: %v", err)
	}
	const expected = "-498.045"
	if got != expected {
		t.Errorf("below tonic: got %q; want %q", got, expected)
	}
}

func TestRegularTritave(t *testing.T) {
	input := "#KEY 2\n! comment\nWorkshop\n2\n150.0\n3"
	got, err := ScalaKeyPitch(input)
	if err != nil {
		t.Fatalf("tritave: %v", err)
	}
	const expected = "1901.955"
	if got != expected {
		t.Errorf("tritave: got %q; want %q", got, expected)
	}
}

func TestRegularTonic(t *testing.T) {
	input := "#KEY 0\n! comment\nWorkshop\n2\n700.0\n1200.0"
	got, err := ScalaKeyPitch(input)
	if err != nil {
		t.Fatalf("tonic: %v", err)
	}
	const expected = "0.000"
	if got != expected {
		t.Errorf("tonic: got %q; want %q", got, expected)
	}
}

func TestRegularDescending(t *testing.T) {
	input := "#KEY 1\n! comment\nWorkshop\n2\n800.0\n3/2"
	got, err := ScalaKeyPitch(input)
	if err == nil {
		t.Fatalf("invalid descending: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
