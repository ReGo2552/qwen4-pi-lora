package phrasecollation

import (
	"testing"
)

func TestAdditionalAllZero(t *testing.T) {
	input := "V000b\nv0A"
	got, err := PhraseCollation(input)
	if err != nil {
		t.Fatalf("all zero: valid input rejected: %v", err)
	}
	want := "v0A\nV000b"
	if got != want {
		t.Errorf("all zero mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOrdinaryPrefix(t *testing.T) {
	input := "a9z\na9"
	got, err := PhraseCollation(input)
	if err != nil {
		t.Fatalf("ordinary prefix: valid input rejected: %v", err)
	}
	want := "a9\na9z"
	if got != want {
		t.Errorf("ordinary prefix mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalEmpty(t *testing.T) {
	input := "\n"
	got, err := PhraseCollation(input)
	if err != nil {
		t.Fatalf("empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
