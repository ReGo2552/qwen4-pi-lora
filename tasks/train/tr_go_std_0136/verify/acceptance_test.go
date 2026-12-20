package icctagviews

import (
	"testing"
)

func TestExtraEndEmpty(t *testing.T) {
	input := "00000001746578740000001000000000"
	got, err := IccTagViews(input)
	if err != nil {
		t.Fatalf("end empty: %v", err)
	}
	const expected = "text:"
	if got != expected {
		t.Errorf("end empty: got %q; want %q", got, expected)
	}
}

func TestExtraOutOfRange(t *testing.T) {
	input := "0000000174657374ffffffff00000004"
	got, err := IccTagViews(input)
	if err == nil {
		t.Fatalf("invalid out of range: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraCutRecord(t *testing.T) {
	input := "0000000100"
	got, err := IccTagViews(input)
	if err == nil {
		t.Fatalf("invalid cut record: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
