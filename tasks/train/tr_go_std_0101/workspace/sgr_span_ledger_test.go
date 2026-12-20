package sgrspanledger

import (
	"testing"
)

func TestRegularSelectiveClear(t *testing.T) {
	input := "\u001b[1;3;31mA\u001b[22mB"
	got, err := SgrSpanLedger(input)
	if err != nil {
		t.Fatalf("selective clear: %v", err)
	}
	const expected = "1,1,1:A\n0,1,1:B"
	if got != expected {
		t.Errorf("selective clear: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyReset(t *testing.T) {
	input := "\u001b[1mR\u001b[mx"
	got, err := SgrSpanLedger(input)
	if err != nil {
		t.Fatalf("empty reset: %v", err)
	}
	const expected = "1,0,-:R\n0,0,-:x"
	if got != expected {
		t.Errorf("empty reset: got %q; want %q", got, expected)
	}
}

func TestRegularSameFont(t *testing.T) {
	input := "a\u001b[90mb"
	got, err := SgrSpanLedger(input)
	if err != nil {
		t.Fatalf("same font: %v", err)
	}
	const expected = "0,0,-:ab"
	if got != expected {
		t.Errorf("same font: got %q; want %q", got, expected)
	}
}

func TestRegularBadCsi(t *testing.T) {
	input := "\u001b[0H"
	got, err := SgrSpanLedger(input)
	if err == nil {
		t.Fatalf("invalid bad csi: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
