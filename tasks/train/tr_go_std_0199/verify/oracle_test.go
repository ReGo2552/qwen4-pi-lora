package committedframes

import (
	"testing"
)

func TestAdditionalSamePageLastWins(t *testing.T) {
	input := "{\"Base\":[\"x\",\"y\"],\"Frames\":[{\"Page\":2,\"Value\":\"B\",\"CommitSize\":0},{\"Page\":2,\"Value\":\"C\",\"CommitSize\":0},{\"Page\":1,\"Value\":\"A\",\"CommitSize\":2},{\"Page\":1,\"Value\":\"X\",\"CommitSize\":0}]}"
	got, err := CommittedFrames(input)
	if err != nil {
		t.Fatalf("same page last wins: valid input rejected: %v", err)
	}
	want := "A,C"
	if got != want {
		t.Errorf("same page last wins mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalTruncatedPending(t *testing.T) {
	input := "{\"Base\":[\"A\"],\"Frames\":[{\"Page\":4,\"Value\":\"unused\",\"CommitSize\":0},{\"Page\":2,\"Value\":\"p\",\"CommitSize\":2},{\"Page\":3,\"Value\":\"q\",\"CommitSize\":4}]}"
	got, err := CommittedFrames(input)
	if err != nil {
		t.Fatalf("truncated pending: valid input rejected: %v", err)
	}
	want := "A,p,q,-"
	if got != want {
		t.Errorf("truncated pending mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadSize(t *testing.T) {
	input := "{\"Base\":[],\"Frames\":[{\"Page\":1,\"Value\":\"a\",\"CommitSize\":-1}]}"
	got, err := CommittedFrames(input)
	if err == nil {
		t.Fatalf("bad size: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
