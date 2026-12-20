package wkbpointmembers

import (
	"testing"
)

func TestExtraOppositeRootOrder(t *testing.T) {
	input := "000000000400000001010100000000000000000008c00000000000000000"
	got, err := WkbPointMembers(input)
	if err != nil {
		t.Fatalf("opposite root order: %v", err)
	}
	const expected = "-3,0"
	if got != expected {
		t.Errorf("opposite root order: got %q; want %q", got, expected)
	}
}

func TestExtraTrailingOctet(t *testing.T) {
	input := "01040000000000000000"
	got, err := WkbPointMembers(input)
	if err == nil {
		t.Fatalf("invalid trailing octet: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNanCoordinate(t *testing.T) {
	input := "00000000040000000100000000017ff80000000000003ff0000000000000"
	got, err := WkbPointMembers(input)
	if err == nil {
		t.Fatalf("invalid NaN coordinate: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
