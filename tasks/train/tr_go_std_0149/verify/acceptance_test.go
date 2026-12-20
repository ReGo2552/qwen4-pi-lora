package shelfcutterorder

import (
	"testing"
)

func TestExtraLetterGroups(t *testing.T) {
	input := "QB 0 .A1\nQA 2 .Z8"
	got, err := ShelfCutterOrder(input)
	if err != nil {
		t.Fatalf("letter groups: %v", err)
	}
	const expected = "QA 2 .Z8\nQB 0 .A1"
	if got != expected {
		t.Errorf("letter groups: got %q; want %q", got, expected)
	}
}

func TestExtraZeroSuffix(t *testing.T) {
	input := "Z 1 .A00\nZ 1 .A0"
	got, err := ShelfCutterOrder(input)
	if err != nil {
		t.Fatalf("zero suffix: %v", err)
	}
	const expected = "Z 1 .A00\nZ 1 .A0"
	if got != expected {
		t.Errorf("zero suffix: got %q; want %q", got, expected)
	}
}

func TestExtraEmpty(t *testing.T) {
	input := ""
	got, err := ShelfCutterOrder(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}
