package inklinedemerits

import (
	"testing"
)

func TestExtraOptimalNotGreedy(t *testing.T) {
	input := "WIDTH 6\nWORD a 3\nWORD b 2\nWORD c 2\nWORD d 5"
	got, err := InkLineDemerits(input)
	if err != nil {
		t.Fatalf("optimal not greedy: %v", err)
	}
	const expected = "a\nb c\nd"
	if got != expected {
		t.Errorf("optimal not greedy: got %q; want %q", got, expected)
	}
}

func TestExtraExact(t *testing.T) {
	input := "WIDTH 4\nWORD x 4\nWORD y 4"
	got, err := InkLineDemerits(input)
	if err != nil {
		t.Fatalf("exact: %v", err)
	}
	const expected = "x\ny"
	if got != expected {
		t.Errorf("exact: got %q; want %q", got, expected)
	}
}

func TestExtraUnknownHeader(t *testing.T) {
	input := "WIDTH 2\nWIDTH 1"
	got, err := InkLineDemerits(input)
	if err == nil {
		t.Fatalf("invalid unknown header: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}

func TestExtraSingleSpace(t *testing.T) {
	input := "WIDTH 3\nWORD a 1\nWORD b 1"
	got, err := InkLineDemerits(input)
	if err != nil {
		t.Fatalf("single space: %v", err)
	}
	const expected = "a b"
	if got != expected {
		t.Errorf("single space: got %q; want %q", got, expected)
	}
}
