package epubfallbacks

import (
	"testing"
)

func TestAdditionalRepeatOne(t *testing.T) {
	input := "{\"Manifest\":[{\"ID\":\"z\",\"Type\":\"ok\",\"Href\":\"z\",\"Fallback\":\"\"}],\"Spine\":[{\"ID\":\"z\"},{\"ID\":\"z\"}],\"Supported\":[\"ok\"]}"
	got, err := EpubFallbacks(input)
	if err != nil {
		t.Fatalf("repeat one: valid input rejected: %v", err)
	}
	want := "z\nz"
	if got != want {
		t.Errorf("repeat one mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingTarget(t *testing.T) {
	input := "{\"Manifest\":[{\"ID\":\"z\",\"Type\":\"raw\",\"Href\":\"z\",\"Fallback\":\"abs\"}],\"Spine\":[{\"ID\":\"z\"}],\"Supported\":[\"ok\"]}"
	got, err := EpubFallbacks(input)
	if err == nil {
		t.Fatalf("missing target: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalEmpty(t *testing.T) {
	input := "{\"Manifest\":[],\"Spine\":[],\"Supported\":[\"ok\"]}"
	got, err := EpubFallbacks(input)
	if err != nil {
		t.Fatalf("empty: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
