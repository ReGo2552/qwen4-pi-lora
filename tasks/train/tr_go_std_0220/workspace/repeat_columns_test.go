package repeatcolumns

import (
	"testing"
)

func TestSpecTwoOccurrences(t *testing.T) {
	input := "[\"-column\",\"a,b\",\"-column\",\"\\\"c,d\\\",\"]"
	got, err := RepeatColumns(input)
	if err != nil {
		t.Fatalf("two occurrences: valid input rejected: %v", err)
	}
	want := "[\"a\",\"b\",\"c,d\",\"\"]"
	if got != want {
		t.Errorf("two occurrences mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecExplicitBlank(t *testing.T) {
	input := "[\"-column\",\"\\\"\\\"\"]"
	got, err := RepeatColumns(input)
	if err != nil {
		t.Fatalf("explicit blank: valid input rejected: %v", err)
	}
	want := "[\"\"]"
	if got != want {
		t.Errorf("explicit blank mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoFlags(t *testing.T) {
	input := "[]"
	got, err := RepeatColumns(input)
	if err != nil {
		t.Fatalf("no flags: valid input rejected: %v", err)
	}
	want := "[]"
	if got != want {
		t.Errorf("no flags mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMalformed(t *testing.T) {
	input := "[\"-column\",\"a\",\"-column\",\"\\\"open\"]"
	got, err := RepeatColumns(input)
	if err == nil {
		t.Fatalf("malformed: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
