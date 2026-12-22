package epubfallbacks

import (
	"testing"
)

func TestSpecSharedFallback(t *testing.T) {
	input := "{\"Manifest\":[{\"ID\":\"a\",\"Type\":\"raw\",\"Href\":\"a.x\",\"Fallback\":\"c\"},{\"ID\":\"b\",\"Type\":\"raw\",\"Href\":\"b.x\",\"Fallback\":\"c\"},{\"ID\":\"c\",\"Type\":\"ok\",\"Href\":\"c.x\",\"Fallback\":\"\"}],\"Spine\":[{\"ID\":\"a\",\"Linear\":\"\"},{\"ID\":\"b\",\"Linear\":\"\"}],\"Supported\":[\"ok\"]}"
	got, err := EpubFallbacks(input)
	if err != nil {
		t.Fatalf("shared fallback: valid input rejected: %v", err)
	}
	want := "c.x\nc.x"
	if got != want {
		t.Errorf("shared fallback mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSkipNonLinear(t *testing.T) {
	input := "{\"Manifest\":[{\"ID\":\"a\",\"Type\":\"ok\",\"Href\":\"a.x\",\"Fallback\":\"\"}],\"Spine\":[{\"ID\":\"bad\",\"Linear\":\"no\"},{\"ID\":\"a\",\"Linear\":\"yes\"}],\"Supported\":[\"ok\"]}"
	got, err := EpubFallbacks(input)
	if err != nil {
		t.Fatalf("skip non-linear: valid input rejected: %v", err)
	}
	want := "a.x"
	if got != want {
		t.Errorf("skip non-linear mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecCycle(t *testing.T) {
	input := "{\"Manifest\":[{\"ID\":\"a\",\"Type\":\"raw\",\"Href\":\"a.x\",\"Fallback\":\"a\"}],\"Spine\":[{\"ID\":\"a\",\"Linear\":\"\"}],\"Supported\":[\"ok\"]}"
	got, err := EpubFallbacks(input)
	if err == nil {
		t.Fatalf("cycle: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
