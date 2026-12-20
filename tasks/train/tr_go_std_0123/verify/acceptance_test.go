package requestbodycopy

import (
	"testing"
)

func TestExtraEmptyLiveBody(t *testing.T) {
	input := "repeat|"
	got, err := RequestBodyCopy(input)
	if err != nil {
		t.Fatalf("empty live body: %v", err)
	}
	const expected = "copy:/0/1"
	if got != expected {
		t.Errorf("empty live body: got %q; want %q", got, expected)
	}
}

func TestExtraReaderFactoryError(t *testing.T) {
	input := "error|note"
	got, err := RequestBodyCopy(input)
	if err != nil {
		t.Fatalf("reader factory error: %v", err)
	}
	const expected = "err/4/0"
	if got != expected {
		t.Errorf("reader factory error: got %q; want %q", got, expected)
	}
}

func TestExtraNil(t *testing.T) {
	input := "nil|xyz"
	got, err := RequestBodyCopy(input)
	if err != nil {
		t.Fatalf("nil: %v", err)
	}
	const expected = "/3/0"
	if got != expected {
		t.Errorf("nil: got %q; want %q", got, expected)
	}
}
