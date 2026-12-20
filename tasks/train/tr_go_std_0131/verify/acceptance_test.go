package quotedlinebudget

import (
	"testing"
)

func TestExtraLiteralCrlf(t *testing.T) {
	input := "4\nA\r\nB"
	got, err := QuotedLineBudget(input)
	if err != nil {
		t.Fatalf("literal CRLF: %v", err)
	}
	const expected = "A\r\nB"
	if got != expected {
		t.Errorf("literal CRLF: got %q; want %q", got, expected)
	}
}

func TestExtraUtf8ByteLimit(t *testing.T) {
	input := "1\n=C3=A9"
	got, err := QuotedLineBudget(input)
	if err == nil {
		t.Fatalf("invalid UTF8 byte limit: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraZeroWithSoftBreak(t *testing.T) {
	input := "0\n=\r\n"
	got, err := QuotedLineBudget(input)
	if err != nil {
		t.Fatalf("zero with soft break: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("zero with soft break: got %q; want %q", got, expected)
	}
}
