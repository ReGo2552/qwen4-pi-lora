package repeatedcolumn

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestRepeatedColumnAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"four shapes", "{\"Levels\":[[0,0,0],[0,1,0],[0,2,0],[0,3,0]]}", "[null,[],[null],[0]]"}, {"middle null", "{\"Levels\":[[0,3,9],[1,2,0],[1,3,-2]]}", "[[9,null,-2]]"}, {"starts with null element", "{\"Levels\":[[0,2,0],[1,3,1]]}", "[[null,1]]"}, {"empty file", "{\"Levels\":[]}", "[]"}, {"single null then repeated empty rows", "{\"Levels\":[[0,2,0],[0,1,0],[0,1,0]]}", "[[null],[],[]]"}, {"populated row with trailing explicit nulls", "{\"Levels\":[[0,3,-7],[1,2,0],[1,2,0],[0,0,0]]}", "[[-7,null,null],null]"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := RepeatedColumn(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := RepeatedColumn("{\"Levels\":[[1,3,0]]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := RepeatedColumn(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
