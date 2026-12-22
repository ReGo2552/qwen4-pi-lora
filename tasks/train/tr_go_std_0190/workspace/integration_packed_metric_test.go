package packedmetric

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestPackedMetricAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"empty packed", "1a001802", "1"}, {"signed zigzag", "1a03030504", "-2 -3 2"}, {"mixed wire", "18011a0202001806", "-1 1 0 3"}, {"skip unknown", "0d180102031804", "2"}, {"unknown length delimited tag contains apparent sample", "12031801001802", "1"}, {"most negative signed word", "18ffffffff0f", "-2147483648"}, {"maximum positive signed word", "1a05feffffff0f", "2147483647"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := PackedMetric(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := PackedMetric("0001")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := PackedMetric(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
