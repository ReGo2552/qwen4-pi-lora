package clockedbuscapture

import (
	"testing"
)

func TestRegularCoalesced(t *testing.T) {
	input := "WIDTH 4\nclock 1 1\ndata 1 7\ndata 2 0\nclock 3 0\nclock 5 1"
	got, err := ClockedBusCapture(input)
	if err != nil {
		t.Fatalf("coalesced: %v", err)
	}
	const expected = "1=7 5=0"
	if got != expected {
		t.Errorf("coalesced: got %q; want %q", got, expected)
	}
}

func TestRegularWideBus(t *testing.T) {
	input := "WIDTH 16\ndata 2 65535\nclock 2 1"
	got, err := ClockedBusCapture(input)
	if err != nil {
		t.Fatalf("wide bus: %v", err)
	}
	const expected = "2=65535"
	if got != expected {
		t.Errorf("wide bus: got %q; want %q", got, expected)
	}
}

func TestRegularInhibited(t *testing.T) {
	input := "WIDTH 2\nclock 0 1\nenable 0 0"
	got, err := ClockedBusCapture(input)
	if err != nil {
		t.Fatalf("inhibited: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("inhibited: got %q; want %q", got, expected)
	}
}

func TestRegularWidthOverflow(t *testing.T) {
	input := "WIDTH 2\ndata 8 4"
	got, err := ClockedBusCapture(input)
	if err == nil {
		t.Fatalf("invalid width overflow: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
