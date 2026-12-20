package packeddecimalreceipt

import (
	"testing"
)

func TestRegularSignedZero(t *testing.T) {
	input := "3\n000d"
	got, err := PackedDecimalReceipt(input)
	if err != nil {
		t.Fatalf("signed zero: %v", err)
	}
	const expected = "0.000"
	if got != expected {
		t.Errorf("signed zero: got %q; want %q", got, expected)
	}
}

func TestRegularPositiveSmall(t *testing.T) {
	input := "4\n012c"
	got, err := PackedDecimalReceipt(input)
	if err != nil {
		t.Fatalf("positive small: %v", err)
	}
	const expected = "0.0012"
	if got != expected {
		t.Errorf("positive small: got %q; want %q", got, expected)
	}
}

func TestRegularNegativeMoney(t *testing.T) {
	input := "2\n12345d"
	got, err := PackedDecimalReceipt(input)
	if err != nil {
		t.Fatalf("negative money: %v", err)
	}
	const expected = "-123.45"
	if got != expected {
		t.Errorf("negative money: got %q; want %q", got, expected)
	}
}
