package pedalcapture

import (
	"testing"
)

func TestExtraRetrigger(t *testing.T) {
	input := "0 on 7\n1 down\n2 off 7\n3 on 7\n4 off 7"
	got, err := PedalCapture(input)
	if err != nil {
		t.Fatalf("retrigger: %v", err)
	}
	const expected = "7:0-3 7:3-4"
	if got != expected {
		t.Errorf("retrigger: got %q; want %q", got, expected)
	}
}

func TestExtraUnknownKeysIgnored(t *testing.T) {
	input := "0 off 77"
	got, err := PedalCapture(input)
	if err != nil {
		t.Fatalf("unknown keys ignored: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("unknown keys ignored: got %q; want %q", got, expected)
	}
}

func TestExtraRange(t *testing.T) {
	input := "9 on 128"
	got, err := PedalCapture(input)
	if err == nil {
		t.Fatalf("invalid range: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraUpWhileHeld(t *testing.T) {
	input := "0 on 12\n1 down\n3 up\n4 off 12"
	got, err := PedalCapture(input)
	if err != nil {
		t.Fatalf("up while held: %v", err)
	}
	const expected = "12:0-4"
	if got != expected {
		t.Errorf("up while held: got %q; want %q", got, expected)
	}
}
