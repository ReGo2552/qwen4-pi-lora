package phrasecollation

import (
	"testing"
)

func TestSpecEqualRunThenSuffix(t *testing.T) {
	input := "a2Z\na02a\na1"
	got, err := PhraseCollation(input)
	if err != nil {
		t.Fatalf("equal run then suffix: valid input rejected: %v", err)
	}
	want := "a1\na02a\na2Z"
	if got != want {
		t.Errorf("equal run then suffix mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPreserveSpelling(t *testing.T) {
	input := "x02\nX2\nx002"
	got, err := PhraseCollation(input)
	if err != nil {
		t.Fatalf("preserve spelling: valid input rejected: %v", err)
	}
	want := "x02\nX2\nx002"
	if got != want {
		t.Errorf("preserve spelling mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLongNumeric(t *testing.T) {
	input := "part100000000000000000001\npart9"
	got, err := PhraseCollation(input)
	if err != nil {
		t.Fatalf("long numeric: valid input rejected: %v", err)
	}
	want := "part9\npart100000000000000000001"
	if got != want {
		t.Errorf("long numeric mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadControl(t *testing.T) {
	input := "hi\u0000x"
	got, err := PhraseCollation(input)
	if err == nil {
		t.Fatalf("bad control: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
