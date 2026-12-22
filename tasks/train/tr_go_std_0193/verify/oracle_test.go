package stretchlanes

import (
	"testing"
)

func TestAdditionalThreeBands(t *testing.T) {
	input := "{\"Samples\":\"#.#.#\",\"Target\":7}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("three bands: valid input rejected: %v", err)
	}
	want := "0,1,2,2,3,4,4"
	if got != want {
		t.Errorf("three bands mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalAllHidden(t *testing.T) {
	input := "{\"Samples\":\"###\",\"Target\":0}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("all hidden: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("all hidden mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalDefaultEnlargement(t *testing.T) {
	input := "{\"Samples\":\"..\",\"Target\":4}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("default enlargement: valid input rejected: %v", err)
	}
	want := "0,0,1,1"
	if got != want {
		t.Errorf("default enlargement mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNoSamples(t *testing.T) {
	input := "{\"Samples\":\"\",\"Target\":0}"
	got, err := StretchLanes(input)
	if err == nil {
		t.Fatalf("no samples: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
