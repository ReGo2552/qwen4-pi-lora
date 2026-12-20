package paxrecordcursor

import (
	"testing"
)

func TestExtraInvalidLeadingZero(t *testing.T) {
	input := "07 a=0\n"
	got, err := PaxRecordCursor(input)
	if err == nil {
		t.Fatalf("invalid invalid leading zero: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraMultipleEquals(t *testing.T) {
	input := "8 k=v=x\n"
	got, err := PaxRecordCursor(input)
	if err != nil {
		t.Fatalf("multiple equals: %v", err)
	}
	const expected = "k=\"v=x\""
	if got != expected {
		t.Errorf("multiple equals: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyStream(t *testing.T) {
	input := ""
	got, err := PaxRecordCursor(input)
	if err != nil {
		t.Fatalf("empty stream: %v", err)
	}
	const expected = ""
	if got != expected {
		t.Errorf("empty stream: got %q; want %q", got, expected)
	}
}
