package pedalcapture

import (
	"testing"
)

func TestRegularNoLateCapture(t *testing.T) {
	input := "0 on 60\n1 down\n2 on 62\n2 down\n3 off 62\n4 off 60\n6 up"
	got, err := PedalCapture(input)
	if err != nil {
		t.Fatalf("no late capture: %v", err)
	}
	const expected = "62:2-3 60:0-6"
	if got != expected {
		t.Errorf("no late capture: got %q; want %q", got, expected)
	}
}

func TestRegularOpenTail(t *testing.T) {
	input := "0 on 1"
	got, err := PedalCapture(input)
	if err != nil {
		t.Fatalf("open tail: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("open tail: got %q; want %q", got, expected)
	}
}

func TestRegularSimultaneousRelease(t *testing.T) {
	input := "0 on 5\n0 on 3\n1 down\n2 off 5\n3 off 3\n4 up"
	got, err := PedalCapture(input)
	if err != nil {
		t.Fatalf("simultaneous release: %v", err)
	}
	const expected = "3:0-4 5:0-4"
	if got != expected {
		t.Errorf("simultaneous release: got %q; want %q", got, expected)
	}
}

func TestRegularReversal(t *testing.T) {
	input := "2 down\n1 up"
	got, err := PedalCapture(input)
	if err == nil {
		t.Fatalf("invalid reversal: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
