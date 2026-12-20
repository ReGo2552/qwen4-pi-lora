package packeddecimalreceipt

import (
	"testing"
)

func TestExtraUnsignedPositive(t *testing.T) {
	input := "0\n9f"
	got, err := PackedDecimalReceipt(input)
	if err != nil {
		t.Fatalf("unsigned positive: %v", err)
	}
	const expected = "9"
	if got != expected {
		t.Errorf("unsigned positive: got %q; want %q", got, expected)
	}
}

func TestExtraBadDigit(t *testing.T) {
	input := "0\nA21C"
	got, err := PackedDecimalReceipt(input)
	if err == nil {
		t.Fatalf("invalid bad digit: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraNoSign(t *testing.T) {
	input := "2\n1231"
	got, err := PackedDecimalReceipt(input)
	if err == nil {
		t.Fatalf("invalid no sign: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraLongInteger(t *testing.T) {
	input := "0\n999999999999999999999999999999999c"
	got, err := PackedDecimalReceipt(input)
	if err != nil {
		t.Fatalf("long integer: %v", err)
	}
	const expected = "999999999999999999999999999999999"
	if got != expected {
		t.Errorf("long integer: got %q; want %q", got, expected)
	}
}
