package segmentedglyphs

import (
	"testing"
)

func TestSpecAdjacentSingles(t *testing.T) {
	input := "{\"Segments\":[[65,65,-60,0],[66,67,1,0]],\"Glyphs\":[],\"Queries\":[65,66,67,68]}"
	got, err := SegmentedGlyphs(input)
	if err != nil {
		t.Fatalf("adjacent singles: valid input rejected: %v", err)
	}
	want := "5 67 68 0"
	if got != want {
		t.Errorf("adjacent singles mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecIndirectMissing(t *testing.T) {
	input := "{\"Segments\":[[30,32,2,2]],\"Glyphs\":[11,0,65535],\"Queries\":[30,31,32]}"
	got, err := SegmentedGlyphs(input)
	if err != nil {
		t.Fatalf("indirect missing: valid input rejected: %v", err)
	}
	want := "13 0 1"
	if got != want {
		t.Errorf("indirect missing mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRelativeBase(t *testing.T) {
	input := "{\"Segments\":[[10,10,1,4],[25,25,-2,4]],\"Glyphs\":[6,9],\"Queries\":[25,10]}"
	got, err := SegmentedGlyphs(input)
	if err != nil {
		t.Fatalf("relative base: valid input rejected: %v", err)
	}
	want := "7 7"
	if got != want {
		t.Errorf("relative base mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDirectWrap(t *testing.T) {
	input := "{\"Segments\":[[0,1,-1,0]],\"Glyphs\":[],\"Queries\":[0]}"
	got, err := SegmentedGlyphs(input)
	if err != nil {
		t.Fatalf("direct wrap: valid input rejected: %v", err)
	}
	want := "65535"
	if got != want {
		t.Errorf("direct wrap mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOddOffset(t *testing.T) {
	input := "{\"Segments\":[[0,2,1,1]],\"Glyphs\":[],\"Queries\":[0]}"
	got, err := SegmentedGlyphs(input)
	if err == nil {
		t.Fatalf("odd offset: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecOutOfBounds(t *testing.T) {
	input := "{\"Segments\":[[1,2,0,2]],\"Glyphs\":[],\"Queries\":[1]}"
	got, err := SegmentedGlyphs(input)
	if err == nil {
		t.Fatalf("out of bounds: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
