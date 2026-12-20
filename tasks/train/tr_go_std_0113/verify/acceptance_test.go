package displayinvalidation

import (
	"testing"
)

func TestExtraSeparateSpans(t *testing.T) {
	input := "PANEL 3 1\nSET 0 0 1\nSET 2 0 2\nFLUSH"
	got, err := DisplayInvalidation(input)
	if err != nil {
		t.Fatalf("separate spans: %v", err)
	}
	const expected = "0:0+1 0:2+1"
	if got != expected {
		t.Errorf("separate spans: got %q; want %q", got, expected)
	}
}

func TestExtraReturnAfterFlush(t *testing.T) {
	input := "PANEL 1 1\nSET 0 0 1\nFLUSH\nSET 0 0 0\nFLUSH"
	got, err := DisplayInvalidation(input)
	if err != nil {
		t.Fatalf("return after flush: %v", err)
	}
	const expected = "0:0+1\n0:0+1"
	if got != expected {
		t.Errorf("return after flush: got %q; want %q", got, expected)
	}
}

func TestExtraResetGeometry(t *testing.T) {
	input := "PANEL 2 2\nPANEL 3 4"
	got, err := DisplayInvalidation(input)
	if err == nil {
		t.Fatalf("invalid reset geometry: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNoReads(t *testing.T) {
	input := "PANEL 1 1"
	got, err := DisplayInvalidation(input)
	if err != nil {
		t.Fatalf("no reads: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("no reads: got %q; want %q", got, expected)
	}
}
