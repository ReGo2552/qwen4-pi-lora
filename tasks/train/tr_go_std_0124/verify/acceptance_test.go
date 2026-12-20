package shutdownerrorchain

import (
	"testing"
)

func TestExtraCanceledAlready(t *testing.T) {
	input := "cancel fail both"
	got, err := ShutdownErrorChain(input)
	if err != nil {
		t.Fatalf("canceled already: %v", err)
	}
	const expected = "false,canceled,close/true/true"
	if got != expected {
		t.Errorf("canceled already: got %q; want %q", got, expected)
	}
}

func TestExtraGracefulEvenCanceled(t *testing.T) {
	input := "cancel"
	got, err := ShutdownErrorChain(input)
	if err != nil {
		t.Fatalf("graceful even canceled: %v", err)
	}
	const expected = "false,canceled/false/false"
	if got != expected {
		t.Errorf("graceful even canceled: got %q; want %q", got, expected)
	}
}

func TestExtraUnusedCloseError(t *testing.T) {
	input := "both"
	got, err := ShutdownErrorChain(input)
	if err != nil {
		t.Fatalf("unused close error: %v", err)
	}
	const expected = "false,stop/false/false"
	if got != expected {
		t.Errorf("unused close error: got %q; want %q", got, expected)
	}
}
