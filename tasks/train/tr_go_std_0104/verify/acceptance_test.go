package ttmlnestedclip

import (
	"testing"
)

func TestExtraMinOfEndAndDuration(t *testing.T) {
	input := "<tt><p id=\"b\" begin=\"2t\" end=\"9t\" dur=\"3t\"/></tt>"
	got, err := TtmlNestedClip(input)
	if err != nil {
		t.Fatalf("min of end and duration: %v", err)
	}
	const expected = "b@2:5"
	if got != expected {
		t.Errorf("min of end and duration: got %q; want %q", got, expected)
	}
}

func TestExtraWholeMissing(t *testing.T) {
	input := "<tt/>"
	got, err := TtmlNestedClip(input)
	if err != nil {
		t.Fatalf("whole missing: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("whole missing: got %q; want %q", got, expected)
	}
}

func TestExtraInvalidUnits(t *testing.T) {
	input := "<tt><div begin=\"1m\"/></tt>"
	got, err := TtmlNestedClip(input)
	if err == nil {
		t.Fatalf("invalid invalid units: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraTwoDocs(t *testing.T) {
	input := "<tt/><tt/>"
	got, err := TtmlNestedClip(input)
	if err == nil {
		t.Fatalf("invalid two docs: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
