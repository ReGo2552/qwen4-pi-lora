package oscargumentcursor

import (
	"testing"
)

func TestExtraStringAndBool(t *testing.T) {
	input := "2f7800002c73540068690000"
	got, err := OscArgumentCursor(input)
	if err != nil {
		t.Fatalf("string and bool: %v", err)
	}
	const expected = "[\"/x\",\"hi\",true]"
	if got != expected {
		t.Errorf("string and bool: got %q; want %q", got, expected)
	}
}

func TestExtraExtraBytes(t *testing.T) {
	input := "2f6f6b002c00000078"
	got, err := OscArgumentCursor(input)
	if err == nil {
		t.Fatalf("invalid extra bytes: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraUnknownTag(t *testing.T) {
	input := "2f6f6b002c660000"
	got, err := OscArgumentCursor(input)
	if err == nil {
		t.Fatalf("invalid unknown tag: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
