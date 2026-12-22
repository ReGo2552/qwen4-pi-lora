package doubleheightcells

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestDoubleHeightCellsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"last letter allowed", "{\"Width\":2,\"Rows\":[[\"DH\",\"Z\"],[\".\",\".\"]]}", ".Z\n.z"}, {"occluded cannot propagate", "{\"Width\":2,\"Rows\":[[\"DH\",\"A\"],[\"DH\",\"B\"],[\".\",\".\"]]}", ".A\n.a\n.."}, {"control below glyph", "{\"Width\":3,\"Rows\":[[\"DH\",\"A\",\".\"],[\".\",\"HIDE\",\"Z\"]]}", ".A.\n.a."}, {"normal row resets", "{\"Width\":3,\"Rows\":[[\"HIDE\",\"A\",\"A\"],[\"B\",\".\",\"C\"]]}", "...\nB.C"}, {"control cell covered by two story letter still clears double mode", "{\"Width\":4,\"Rows\":[[\"DH\",\"A\",\".\",\".\"],[\"DH\",\"SH\",\"B\",\".\"],[\".\",\".\",\"C\",\"Z\"]]}", ".A..\n.aB.\n..CZ"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := DoubleHeightCells(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := DoubleHeightCells("{\"Width\":2,\"Rows\":[[\"A\"]]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := DoubleHeightCells(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
