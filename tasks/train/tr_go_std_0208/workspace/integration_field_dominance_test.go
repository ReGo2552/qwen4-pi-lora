package fielddominance

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestFieldDominanceAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"tag options are not a name", "{\"Fields\":[{\"Name\":\"A\",\"Depth\":1,\"Tag\":\",omitempty\",\"Exported\":true},{\"Name\":\"Z\",\"Depth\":1,\"Tag\":\"A\",\"Exported\":true}]}", "A=1"}, {"shallower field wins", "{\"Fields\":[{\"Name\":\"Cap\",\"Depth\":2,\"Tag\":\"x\",\"Exported\":true},{\"Name\":\"Near\",\"Depth\":1,\"Tag\":\"x\",\"Exported\":true}]}", "x=1"}, {"conflict hides deeper", "{\"Fields\":[{\"Name\":\"A\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true},{\"Name\":\"A\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true},{\"Name\":\"v\",\"Depth\":2,\"Tag\":\"A\",\"Exported\":true}]}", ""}, {"skip omitted", "{\"Fields\":[{\"Name\":\"X\",\"Depth\":0,\"Tag\":\"-\",\"Exported\":true},{\"Name\":\"Q\",\"Depth\":0,\"Tag\":\"ok\",\"Exported\":false},{\"Name\":\"Visible\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true}]}", "Visible=2"}, {"no fields", "{\"Fields\":[]}", ""}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := FieldDominance(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := FieldDominance("{\"Fields\":[{\"Name\":\"X\",\"Depth\":-1,\"Tag\":\"\",\"Exported\":true}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := FieldDominance(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
