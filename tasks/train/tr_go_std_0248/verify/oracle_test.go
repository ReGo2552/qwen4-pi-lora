package intltextchunk

import (
	"testing"
)

func TestAdditionalCompressedUnicode(t *testing.T) {
	input := "4465736372697074696f6e000100727500d098d0bcd18f00789cbb30ff62c3851d17365dd87ab1090038b008a3"
	got, err := IntlTextChunk(input)
	if err != nil {
		t.Fatalf("compressed unicode: valid input rejected: %v", err)
	}
	want := "[\"Description\",\"ru\",\"Имя\",\"Привет\"]"
	if got != want {
		t.Errorf("compressed unicode mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnlocalized(t *testing.T) {
	input := "4e616d650000000000616263"
	got, err := IntlTextChunk(input)
	if err != nil {
		t.Fatalf("unlocalized: valid input rejected: %v", err)
	}
	want := "[\"Name\",\"\",\"\",\"abc\"]"
	if got != want {
		t.Errorf("unlocalized mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnsupportedFlag(t *testing.T) {
	input := "41000200000061"
	got, err := IntlTextChunk(input)
	if err == nil {
		t.Fatalf("unsupported flag: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
