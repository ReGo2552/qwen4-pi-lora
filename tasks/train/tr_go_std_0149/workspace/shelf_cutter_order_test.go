package shelfcutterorder

import (
	"testing"
)

func TestRegularDecimalEqualStable(t *testing.T) {
	input := "QA 3 .A20\nQA 3 .A2\nQA 3 .A12"
	got, err := ShelfCutterOrder(input)
	if err != nil {
		t.Fatalf("decimal equal stable: %v", err)
	}
	const expected = "QA 3 .A12\nQA 3 .A20\nQA 3 .A2"
	if got != expected {
		t.Errorf("decimal equal stable: got %q; want %q", got, expected)
	}
}

func TestRegularNumericHeading(t *testing.T) {
	input := "A 12 .Z5\nA 9 .Z1"
	got, err := ShelfCutterOrder(input)
	if err != nil {
		t.Fatalf("numeric heading: %v", err)
	}
	const expected = "A 9 .Z1\nA 12 .Z5"
	if got != expected {
		t.Errorf("numeric heading: got %q; want %q", got, expected)
	}
}

func TestRegularBadCutter(t *testing.T) {
	input := "BC 3 .abc"
	got, err := ShelfCutterOrder(input)
	if err == nil {
		t.Fatalf("invalid bad cutter: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
