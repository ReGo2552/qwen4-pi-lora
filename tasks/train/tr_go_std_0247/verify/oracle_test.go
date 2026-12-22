package isbnbridge

import (
	"testing"
)

func TestAdditionalLowercaseCheck(t *testing.T) {
	input := " 0-8044-2957-x "
	got, err := IsbnBridge(input)
	if err != nil {
		t.Fatalf("lowercase check: valid input rejected: %v", err)
	}
	want := "9780804429573"
	if got != want {
		t.Errorf("lowercase check mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalZeroPrefix(t *testing.T) {
	input := "0000000000"
	got, err := IsbnBridge(input)
	if err != nil {
		t.Fatalf("zero prefix: valid input rejected: %v", err)
	}
	want := "9780000000002"
	if got != want {
		t.Errorf("zero prefix mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSize(t *testing.T) {
	input := "123"
	got, err := IsbnBridge(input)
	if err == nil {
		t.Fatalf("size: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
