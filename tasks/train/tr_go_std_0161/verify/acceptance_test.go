package ihexlinearmap

import (
	"testing"
)

func TestExtraNoEof(t *testing.T) {
	input := ":020000040000FA"
	got, err := IhexLinearMap(input)
	if err == nil {
		t.Fatalf("invalid no eof: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraConflict(t *testing.T) {
	input := ":010008006196\n:010008006295\n:00000001FF"
	got, err := IhexLinearMap(input)
	if err == nil {
		t.Fatalf("invalid conflict: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraOnlyEof(t *testing.T) {
	input := ":00000001FF"
	got, err := IhexLinearMap(input)
	if err != nil {
		t.Fatalf("only eof: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("only eof: got %q; want %q", got, expected)
	}
}

func TestExtraLastByte(t *testing.T) {
	input := ":01FFFF0051B0\n:00000001FF"
	got, err := IhexLinearMap(input)
	if err != nil {
		t.Fatalf("last byte: %v", err)
	}
	const expected = "0000ffff=51"
	if got != expected {
		t.Errorf("last byte: got %q; want %q", got, expected)
	}
}
