package bufferedsuffix

import (
	"testing"
)

func TestSpecBodyLookedAhead(t *testing.T) {
	input := "{\"Kind\":\"rgb\"}ABC"
	got, err := BufferedSuffix(input)
	if err != nil {
		t.Fatalf("body looked ahead: valid input rejected: %v", err)
	}
	want := "rgb|414243"
	if got != want {
		t.Errorf("body looked ahead mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecWhitespaceRetained(t *testing.T) {
	input := "{\"Kind\":\"doc\"}\n\nabc"
	got, err := BufferedSuffix(input)
	if err != nil {
		t.Fatalf("whitespace retained: valid input rejected: %v", err)
	}
	want := "doc|0a0a616263"
	if got != want {
		t.Errorf("whitespace retained mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoSuffix(t *testing.T) {
	input := "{\"Kind\":\"n\"}"
	got, err := BufferedSuffix(input)
	if err != nil {
		t.Fatalf("no suffix: valid input rejected: %v", err)
	}
	want := "n|"
	if got != want {
		t.Errorf("no suffix mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMalformed(t *testing.T) {
	input := "{\"Kind\":"
	got, err := BufferedSuffix(input)
	if err == nil {
		t.Fatalf("malformed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
