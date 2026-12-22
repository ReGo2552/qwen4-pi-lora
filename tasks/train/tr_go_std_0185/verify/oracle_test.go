package stemchoice

import (
	"testing"
)

func TestAdditionalNestedDir(t *testing.T) {
	input := "{\"Target\":\"a/b/c.s\",\"Rules\":[{\"Pattern\":\"%.s\",\"Prereqs\":[\"%.S\",\"asm\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("nested dir: valid input rejected: %v", err)
	}
	want := "a/b/c.S asm"
	if got != want {
		t.Errorf("nested dir mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnmatched(t *testing.T) {
	input := "{\"Target\":\"a.lib\",\"Rules\":[{\"Pattern\":\"%.o\",\"Prereqs\":[\"%.c\"]}]}"
	got, err := StemChoice(input)
	if err == nil {
		t.Fatalf("unmatched: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTwoCandidates(t *testing.T) {
	input := "{\"Target\":\"aaa\",\"Rules\":[{\"Pattern\":\"a%\",\"Prereqs\":[\"lead\"]},{\"Pattern\":\"%a\",\"Prereqs\":[\"tail\"]}]}"
	got, err := StemChoice(input)
	if err != nil {
		t.Fatalf("two candidates: valid input rejected: %v", err)
	}
	want := "lead"
	if got != want {
		t.Errorf("two candidates mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
