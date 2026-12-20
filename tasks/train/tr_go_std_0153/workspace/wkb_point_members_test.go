package wkbpointmembers

import (
	"testing"
)

func TestRegularMixedChildOrders(t *testing.T) {
	input := "01040000000200000000000000014000000000000000bff00000000000000101000000000000000000f83f0000000000001040"
	got, err := WkbPointMembers(input)
	if err != nil {
		t.Fatalf("mixed child orders: %v", err)
	}
	const expected = "2,-1 1.5,4"
	if got != expected {
		t.Errorf("mixed child orders: got %q; want %q", got, expected)
	}
}

func TestRegularEmptyCollection(t *testing.T) {
	input := "000000000400000000"
	got, err := WkbPointMembers(input)
	if err != nil {
		t.Fatalf("empty collection: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty collection: got %q; want %q", got, expected)
	}
}

func TestRegularNestedWrongKind(t *testing.T) {
	input := "010400000001000000010200000000000000000000000000000000000040"
	got, err := WkbPointMembers(input)
	if err == nil {
		t.Fatalf("invalid nested wrong kind: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
