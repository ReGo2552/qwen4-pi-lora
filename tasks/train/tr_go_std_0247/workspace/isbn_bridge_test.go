package isbnbridge

import (
	"testing"
)

func TestSpecKnownBook(t *testing.T) {
	input := "0-306-40615-2"
	got, err := IsbnBridge(input)
	if err != nil {
		t.Fatalf("known book: valid input rejected: %v", err)
	}
	want := "9780306406157"
	if got != want {
		t.Errorf("known book mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCheckX(t *testing.T) {
	input := "0-8044-2957-X"
	got, err := IsbnBridge(input)
	if err != nil {
		t.Fatalf("check X: valid input rejected: %v", err)
	}
	want := "9780804429573"
	if got != want {
		t.Errorf("check X mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOldMismatch(t *testing.T) {
	input := "0306406151"
	got, err := IsbnBridge(input)
	if err == nil {
		t.Fatalf("old mismatch: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecXElsewhere(t *testing.T) {
	input := "0X06406152"
	got, err := IsbnBridge(input)
	if err == nil {
		t.Fatalf("X elsewhere: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
