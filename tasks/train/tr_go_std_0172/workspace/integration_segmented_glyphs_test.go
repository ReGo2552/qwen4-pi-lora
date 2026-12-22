package segmentedglyphs

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestSegmentedGlyphsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"adjacent singles", "{\"Segments\":[[65,65,-60,0],[66,67,1,0]],\"Glyphs\":[],\"Queries\":[65,66,67,68]}", "5 67 68 0"}, {"indirect missing", "{\"Segments\":[[30,32,2,2]],\"Glyphs\":[11,0,65535],\"Queries\":[30,31,32]}", "13 0 1"}, {"relative base", "{\"Segments\":[[10,10,1,4],[25,25,-2,4]],\"Glyphs\":[6,9],\"Queries\":[25,10]}", "7 7"}, {"direct wrap", "{\"Segments\":[[0,1,-1,0]],\"Glyphs\":[],\"Queries\":[0]}", "65535"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := SegmentedGlyphs(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := SegmentedGlyphs("{\"Segments\":[[0,2,1,1]],\"Glyphs\":[],\"Queries\":[0]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := SegmentedGlyphs(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
