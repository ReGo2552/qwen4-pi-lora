package recordoverlays

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestRecordOverlaysAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"default occurs", "{\"Fields\":[{\"Name\":\"X\",\"Bytes\":3,\"Occurs\":0,\"Redefines\":\"\"}]}", "X@0:3;size=3"}, {"short overlay", "{\"Fields\":[{\"Name\":\"A\",\"Bytes\":8,\"Occurs\":1,\"Redefines\":\"\"},{\"Name\":\"B\",\"Bytes\":1,\"Occurs\":2,\"Redefines\":\"A\"},{\"Name\":\"C\",\"Bytes\":1,\"Occurs\":1,\"Redefines\":\"\"}]}", "A@0:8,B@0:2,C@8:1;size=9"}, {"wider view", "{\"Fields\":[{\"Name\":\"X\",\"Bytes\":2,\"Occurs\":2,\"Redefines\":\"\"},{\"Name\":\"Y\",\"Bytes\":7,\"Occurs\":1,\"Redefines\":\"X\"}]}", "X@0:4,Y@0:7;size=7"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := RecordOverlays(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := RecordOverlays("{\"Fields\":[{\"Name\":\"Q\",\"Bytes\":2,\"Occurs\":1,\"Redefines\":\"\"},{\"Name\":\"Q\",\"Bytes\":2,\"Occurs\":1,\"Redefines\":\"\"}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := RecordOverlays(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
