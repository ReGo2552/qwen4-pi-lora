package pageddirectory

import (
	"testing"
)

func TestAdditionalOneEntry(t *testing.T) {
	input := "{\"Files\":[\"books/y\"],\"Dir\":\"books\",\"Page\":4}"
	got, err := PagedDirectory(input)
	if err != nil {
		t.Fatalf("one entry: valid input rejected: %v", err)
	}
	want := "y"
	if got != want {
		t.Errorf("one entry mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadPath(t *testing.T) {
	input := "{\"Files\":[\"../a\"],\"Dir\":\".\",\"Page\":1}"
	got, err := PagedDirectory(input)
	if err == nil {
		t.Fatalf("bad path: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalUnknownDir(t *testing.T) {
	input := "{\"Files\":[\"abc\"],\"Dir\":\"other\",\"Page\":1}"
	got, err := PagedDirectory(input)
	if err == nil {
		t.Fatalf("unknown dir: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
