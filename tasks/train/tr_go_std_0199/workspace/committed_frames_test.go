package committedframes

import (
	"testing"
)

func TestSpecReplaceBeforeMarker(t *testing.T) {
	input := "{\"Base\":[\"a\"],\"Frames\":[{\"Page\":1,\"Value\":\"b\",\"CommitSize\":0},{\"Page\":1,\"Value\":\"c\",\"CommitSize\":1}]}"
	got, err := CommittedFrames(input)
	if err != nil {
		t.Fatalf("replace before marker: valid input rejected: %v", err)
	}
	want := "c"
	if got != want {
		t.Errorf("replace before marker mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDropTail(t *testing.T) {
	input := "{\"Base\":[\"A\",\"B\"],\"Frames\":[{\"Page\":1,\"Value\":\"z\",\"CommitSize\":1},{\"Page\":3,\"Value\":\"Y\",\"CommitSize\":3}]}"
	got, err := CommittedFrames(input)
	if err != nil {
		t.Fatalf("drop tail: valid input rejected: %v", err)
	}
	want := "z,-,Y"
	if got != want {
		t.Errorf("drop tail mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUncommitted(t *testing.T) {
	input := "{\"Base\":[\"a\",\"b\"],\"Frames\":[{\"Page\":2,\"Value\":\"c\",\"CommitSize\":0}]}"
	got, err := CommittedFrames(input)
	if err != nil {
		t.Fatalf("uncommitted: valid input rejected: %v", err)
	}
	want := "a,b"
	if got != want {
		t.Errorf("uncommitted mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecGrowthGap(t *testing.T) {
	input := "{\"Base\":[],\"Frames\":[{\"Page\":3,\"Value\":\"Z\",\"CommitSize\":3}]}"
	got, err := CommittedFrames(input)
	if err != nil {
		t.Fatalf("growth gap: valid input rejected: %v", err)
	}
	want := "-,-,Z"
	if got != want {
		t.Errorf("growth gap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecZeroPage(t *testing.T) {
	input := "{\"Base\":[\"x\"],\"Frames\":[{\"Page\":0,\"Value\":\"ignored\",\"CommitSize\":0}]}"
	got, err := CommittedFrames(input)
	if err == nil {
		t.Fatalf("zero page: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecInvalidLabel(t *testing.T) {
	input := "{\"Base\":[\"x,y\"],\"Frames\":[]}"
	got, err := CommittedFrames(input)
	if err == nil {
		t.Fatalf("invalid label: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
