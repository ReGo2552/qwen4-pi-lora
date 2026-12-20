package bytewindowwriter

import (
	"testing"
)

func TestExtraRetryFirstByte(t *testing.T) {
	input := "0 2 0|HELLO"
	got, err := ByteWindowWriter(input)
	if err != nil {
		t.Fatalf("retry first byte: %v", err)
	}
	const expected = "0:true 5:false/HE"
	if got != expected {
		t.Errorf("retry first byte: got %q; want %q", got, expected)
	}
}

func TestExtraZeroInput(t *testing.T) {
	input := "0 4 9|"
	got, err := ByteWindowWriter(input)
	if err != nil {
		t.Fatalf("zero input: %v", err)
	}
	const expected = "0:false/"
	if got != expected {
		t.Errorf("zero input: got %q; want %q", got, expected)
	}
}

func TestExtraWindowUnfilled(t *testing.T) {
	input := "1 8 9|ab,c"
	got, err := ByteWindowWriter(input)
	if err != nil {
		t.Fatalf("window unfilled: %v", err)
	}
	const expected = "2:false 1:false/bc"
	if got != expected {
		t.Errorf("window unfilled: got %q; want %q", got, expected)
	}
}
