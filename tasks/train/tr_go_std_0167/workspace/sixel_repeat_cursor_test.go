package sixelrepeatcursor

import (
	"testing"
)

func TestRegularNextBandResets(t *testing.T) {
	input := "!2@-@"
	got, err := SixelRepeatCursor(input)
	if err != nil {
		t.Fatalf("next band resets: %v", err)
	}
	const expected = "3@0,0..1,6"
	if got != expected {
		t.Errorf("next band resets: got %q; want %q", got, expected)
	}
}

func TestRegularOverlay(t *testing.T) {
	input := "@$A"
	got, err := SixelRepeatCursor(input)
	if err != nil {
		t.Fatalf("overlay: %v", err)
	}
	const expected = "2@0,0..0,1"
	if got != expected {
		t.Errorf("overlay: got %q; want %q", got, expected)
	}
}

func TestRegularBlank(t *testing.T) {
	input := "!5?"
	got, err := SixelRepeatCursor(input)
	if err != nil {
		t.Fatalf("blank: %v", err)
	}
	const expected = "empty"
	if got != expected {
		t.Errorf("blank: got %q; want %q", got, expected)
	}
}
