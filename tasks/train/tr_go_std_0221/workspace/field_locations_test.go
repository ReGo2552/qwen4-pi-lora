package fieldlocations

import (
	"testing"
)

func TestSpecMultiline(t *testing.T) {
	input := "a,\"b\nc\",d\nx,y"
	got, err := FieldLocations(input)
	if err != nil {
		t.Fatalf("multiline: valid input rejected: %v", err)
	}
	want := "1:1,1:3,2:4\n3:1,3:3"
	if got != want {
		t.Errorf("multiline mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecByteColumn(t *testing.T) {
	input := "é,k"
	got, err := FieldLocations(input)
	if err != nil {
		t.Fatalf("byte column: valid input rejected: %v", err)
	}
	want := "1:1,1:4"
	if got != want {
		t.Errorf("byte column mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadQuotes(t *testing.T) {
	input := "\"oops"
	got, err := FieldLocations(input)
	if err == nil {
		t.Fatalf("bad quotes: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
