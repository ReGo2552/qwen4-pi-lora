package alternativelinks

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestAlternativeLinksAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"leading comment", "  # operators\nSHOW", "auto:-"}, {"auto ties", "INSTALL z 2\nINSTALL a 2\nSHOW", "auto:a"}, {"manual upgrade", "INSTALL x 1 p=A\nPICK x\nINSTALL y 9\nINSTALL x -1 q=B\nSHOW", "manual:x q=B"}, {"removed default", "INSTALL x -4\nPICK x\nREMOVE x\nSHOW", "auto:-"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := AlternativeLinks(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := AlternativeLinks("PICK p")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := AlternativeLinks(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
