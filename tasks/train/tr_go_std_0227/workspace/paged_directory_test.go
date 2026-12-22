package pageddirectory

import (
	"testing"
)

func TestSpecPartial(t *testing.T) {
	input := "{\"Files\":[\"d/c\",\"d/b\",\"d/a\"],\"Dir\":\"d\",\"Page\":2}"
	got, err := PagedDirectory(input)
	if err != nil {
		t.Fatalf("partial: valid input rejected: %v", err)
	}
	want := "a,b/c"
	if got != want {
		t.Errorf("partial mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExact(t *testing.T) {
	input := "{\"Files\":[\"a\",\"b\"],\"Dir\":\".\",\"Page\":1}"
	got, err := PagedDirectory(input)
	if err != nil {
		t.Fatalf("exact: valid input rejected: %v", err)
	}
	want := "a/b"
	if got != want {
		t.Errorf("exact mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDirectoryEntry(t *testing.T) {
	input := "{\"Files\":[\"m/x\",\"a\"],\"Dir\":\".\",\"Page\":5}"
	got, err := PagedDirectory(input)
	if err != nil {
		t.Fatalf("directory entry: valid input rejected: %v", err)
	}
	want := "a,m"
	if got != want {
		t.Errorf("directory entry mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRegular(t *testing.T) {
	input := "{\"Files\":[\"a\"],\"Dir\":\"a\",\"Page\":1}"
	got, err := PagedDirectory(input)
	if err == nil {
		t.Fatalf("regular: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
