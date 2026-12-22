package bufferedsuffix

import (
	"testing"
)

func TestAdditionalSecondObjectIsData(t *testing.T) {
	input := "{\"Kind\":\"x\"}{}"
	got, err := BufferedSuffix(input)
	if err != nil {
		t.Fatalf("second object is data: valid input rejected: %v", err)
	}
	want := "x|7b7d"
	if got != want {
		t.Errorf("second object is data mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingKind(t *testing.T) {
	input := "{}payload"
	got, err := BufferedSuffix(input)
	if err == nil {
		t.Fatalf("missing kind: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalUtf8Tail(t *testing.T) {
	input := "{\"Kind\":\"name\"}é"
	got, err := BufferedSuffix(input)
	if err != nil {
		t.Fatalf("utf8 tail: valid input rejected: %v", err)
	}
	want := "name|c3a9"
	if got != want {
		t.Errorf("utf8 tail mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
