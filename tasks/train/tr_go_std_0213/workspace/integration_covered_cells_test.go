package coveredcells

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestCoveredCellsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"defaults", "{\"Rows\":[{\"Repeat\":0,\"Cells\":[{\"Value\":\"A\",\"Repeat\":0,\"Span\":0,\"Covered\":false},{\"Value\":\"B\",\"Repeat\":0,\"Span\":0,\"Covered\":false}]}]}", "[[\"A\",\"B\"]]"}, {"three columns", "{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"X\",\"Repeat\":1,\"Span\":3,\"Covered\":false},{\"Value\":\"\",\"Repeat\":2,\"Span\":0,\"Covered\":true},{\"Value\":\"Y\",\"Repeat\":1,\"Span\":0,\"Covered\":false}]}]}", "[[\"X\",\"\",\"\",\"Y\"]]"}, {"repeat row", "{\"Rows\":[{\"Repeat\":2,\"Cells\":[{\"Value\":\"a\",\"Repeat\":2,\"Span\":1,\"Covered\":false}]}]}", "[[\"a\",\"a\"],[\"a\",\"a\"]]"}, {"empty sheet", "{\"Rows\":[]}", "[]"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := CoveredCells(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := CoveredCells("{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"x\",\"Repeat\":1,\"Span\":2,\"Covered\":false}]}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := CoveredCells(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
