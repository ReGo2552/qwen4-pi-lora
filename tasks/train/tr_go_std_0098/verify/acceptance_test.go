package bridgecontracttable

import (
	"testing"
)

func TestExtraGrandSlam(t *testing.T) {
	input := "7 NT - V 13"
	got, err := BridgeContractTable(input)
	if err != nil {
		t.Fatalf("grand slam: %v", err)
	}
	const expected = "2220"
	if got != expected {
		t.Errorf("grand slam: got %q; want %q", got, expected)
	}
}

func TestExtraRedoubledDown(t *testing.T) {
	input := "6 NT XX V 10"
	got, err := BridgeContractTable(input)
	if err != nil {
		t.Fatalf("redoubled down: %v", err)
	}
	const expected = "-1000"
	if got != expected {
		t.Errorf("redoubled down: got %q; want %q", got, expected)
	}
}

func TestExtraMinorOvertrick(t *testing.T) {
	input := "2 C - N 9"
	got, err := BridgeContractTable(input)
	if err != nil {
		t.Fatalf("minor overtrick: %v", err)
	}
	const expected = "110"
	if got != expected {
		t.Errorf("minor overtrick: got %q; want %q", got, expected)
	}
}

func TestExtraUnknownStrain(t *testing.T) {
	input := "3 Z - N 8"
	got, err := BridgeContractTable(input)
	if err == nil {
		t.Fatalf("invalid unknown strain: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
