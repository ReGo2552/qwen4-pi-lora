package displayinvalidation

import (
	"testing"
)

func TestRegularDifferentColorsMerge(t *testing.T) {
	input := "PANEL 3 2\nSET 0 1 255\nSET 1 1 3\nFLUSH\nFLUSH"
	got, err := DisplayInvalidation(input)
	if err != nil {
		t.Fatalf("different colors merge: %v", err)
	}
	const expected = "1:0+2\nclean"
	if got != expected {
		t.Errorf("different colors merge: got %q; want %q", got, expected)
	}
}

func TestRegularEraseBeforeFlush(t *testing.T) {
	input := "PANEL 1 1\nSET 0 0 4\nSET 0 0 0\nFLUSH"
	got, err := DisplayInvalidation(input)
	if err != nil {
		t.Fatalf("erase before flush: %v", err)
	}
	const expected = "clean"
	if got != expected {
		t.Errorf("erase before flush: got %q; want %q", got, expected)
	}
}

func TestRegularForceOnce(t *testing.T) {
	input := "PANEL 2 2\nFULL\nFULL\nFLUSH\nFLUSH"
	got, err := DisplayInvalidation(input)
	if err != nil {
		t.Fatalf("force once: %v", err)
	}
	const expected = "0:0+2 1:0+2\nclean"
	if got != expected {
		t.Errorf("force once: got %q; want %q", got, expected)
	}
}

func TestRegularInvalidPixel(t *testing.T) {
	input := "PANEL 1 2\nSET 1 1 0"
	got, err := DisplayInvalidation(input)
	if err == nil {
		t.Fatalf("invalid invalid pixel: accepted %q as %q", input, got)
	}
	if got != "" {
		t.Errorf("rejected input yielded partial output: %q", got)
	}
}
