package fdprobeposition

import (
	"testing"
)

func TestExtraPriorBeyondEnd(t *testing.T) {
	input := "8 0|TRACE"
	got, err := FdProbePosition(input)
	if err != nil {
		t.Fatalf("prior beyond end: %v", err)
	}
	const expected = "TRAC:true@8"
	if got != expected {
		t.Errorf("prior beyond end: got %q; want %q", got, expected)
	}
}

func TestExtraZeroOffset(t *testing.T) {
	input := "0 0|BCDF"
	got, err := FdProbePosition(input)
	if err != nil {
		t.Fatalf("zero offset: %v", err)
	}
	const expected = "BCDF:true@0"
	if got != expected {
		t.Errorf("zero offset: got %q; want %q", got, expected)
	}
}

func TestExtraEmptyFile(t *testing.T) {
	input := "0 0|"
	got, err := FdProbePosition(input)
	if err != nil {
		t.Fatalf("empty file: %v", err)
	}
	const expected = ":false@0"
	if got != expected {
		t.Errorf("empty file: got %q; want %q", got, expected)
	}
}
