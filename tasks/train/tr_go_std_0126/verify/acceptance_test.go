package gracehookstack

import (
	"testing"
)

func TestExtraEmpty(t *testing.T) {
	input := ""
	got, err := GraceHookStack(input)
	if err != nil {
		t.Fatalf("empty: %v", err)
	}
	const expected = "//ok"
	if got != expected {
		t.Errorf("empty: got %q; want %q", got, expected)
	}
}

func TestExtraSingleFailure(t *testing.T) {
	input := "!one"
	got, err := GraceHookStack(input)
	if err != nil {
		t.Fatalf("single failure: %v", err)
	}
	const expected = "!one/!one"
	if got != expected {
		t.Errorf("single failure: got %q; want %q", got, expected)
	}
}

func TestExtraNilMiddle(t *testing.T) {
	input := "a - z"
	got, err := GraceHookStack(input)
	if err != nil {
		t.Fatalf("nil middle: %v", err)
	}
	const expected = "z,a//ok"
	if got != expected {
		t.Errorf("nil middle: got %q; want %q", got, expected)
	}
}
