package lspbodyframer

import (
	"testing"
)

func TestExtraPartial(t *testing.T) {
	input := "Content-Length:3\r\n\r\nxy"
	got, err := LspBodyFramer(input)
	if err == nil {
		t.Fatalf("invalid partial: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraUnknownHeader(t *testing.T) {
	input := "X: y\r\nContent-Length:1\r\n\r\nz"
	got, err := LspBodyFramer(input)
	if err != nil {
		t.Fatalf("unknown header: %v", err)
	}
	const expected = "\"z\""
	if got != expected {
		t.Errorf("unknown header: got %q; want %q", got, expected)
	}
}

func TestExtraNondecimal(t *testing.T) {
	input := "Content-Length:+1\r\n\r\nx"
	got, err := LspBodyFramer(input)
	if err == nil {
		t.Fatalf("invalid nondecimal: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
