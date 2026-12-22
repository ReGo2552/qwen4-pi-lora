package segmentedglyphs

import (
	"testing"
)

func TestAdditionalLastWord(t *testing.T) {
	input := "{\"Segments\":[[1,1,0,0],[2,4,-3,2]],\"Glyphs\":[3,0,4],\"Queries\":[4,2,3]}"
	got, err := SegmentedGlyphs(input)
	if err != nil {
		t.Fatalf("last word: valid input rejected: %v", err)
	}
	want := "1 0 0"
	if got != want {
		t.Errorf("last word mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOverlap(t *testing.T) {
	input := "{\"Segments\":[[1,2,0,0],[2,3,0,0]],\"Glyphs\":[],\"Queries\":[1]}"
	got, err := SegmentedGlyphs(input)
	if err == nil {
		t.Fatalf("overlap: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalSupplementary(t *testing.T) {
	input := "{\"Segments\":[],\"Glyphs\":[],\"Queries\":[65536]}"
	got, err := SegmentedGlyphs(input)
	if err == nil {
		t.Fatalf("supplementary: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalBelowFirst(t *testing.T) {
	input := "{\"Segments\":[[8,8,2,2]],\"Glyphs\":[0],\"Queries\":[1,8]}"
	got, err := SegmentedGlyphs(input)
	if err != nil {
		t.Fatalf("below first: valid input rejected: %v", err)
	}
	want := "0 0"
	if got != want {
		t.Errorf("below first mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
