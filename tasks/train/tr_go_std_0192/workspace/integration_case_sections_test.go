package casesections

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestCaseSectionsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"indented comment", "pre\n  % IF broken\npost", "pre post"}, {"inactive nested case", "IF 1 hidden IF 0 leak END OR yes END", "yes"}, {"fallback", "IF 5 z OR a ELSE other END", "other"}, {"nested selected", "IF 0 start IF 1 x OR y END stop END", "start y stop"}, {"inactive nested else may not leak", "IF 1 IF 9 a ELSE nested END OR selected END tail", "selected tail"}, {"case arm numbering across nested alternatives", "IF 2 first OR IF 0 discarded OR more END OR yes ELSE fallback END", "yes"}, {"empty explicit alternative suppresses fallback", "A IF 1 x OR ELSE no END B", "A B"}, {"negative nested selection in active parent", "IF 0 a IF -2 x ELSE y END z END", "a y z"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := CaseSections(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := CaseSections("IF 0 chosen OR IF 1 invalid END")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := CaseSections(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
