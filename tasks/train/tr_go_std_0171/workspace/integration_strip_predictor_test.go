package strippredictor

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestStripPredictorAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"missing predictor", "{\"Width\":2,\"Channels\":1,\"RowsPerStrip\":1,\"Predictor\":0,\"Strips\":[\"1020\"]}", "1020"}, {"two independent scanlines", "{\"Width\":3,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":2,\"Strips\":[\"050102060201\"]}", "050608/060809"}, {"two channel wrap", "{\"Width\":2,\"Channels\":2,\"RowsPerStrip\":1,\"Predictor\":2,\"Strips\":[\"fe01ff03\"]}", "fe01fd04"}, {"last strip short", "{\"Width\":1,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":1,\"Strips\":[\"aabb\",\"cc\"]}", "aa/bb/cc"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := StripPredictor(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := StripPredictor("{\"Width\":1,\"Channels\":1,\"RowsPerStrip\":2,\"Predictor\":1,\"Strips\":[\"ff\",\"ab\"]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := StripPredictor(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
