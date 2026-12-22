package spinepaths

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestSpinePathsAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"exchange", "A\tB\tC\n*x\t.\t*x", "C,B,A"}, {"split then join", "A\tB\n*^\t.\n*v\t*v\t.", "Aa,Ab,B\nAa+Ab,B"}, {"drop all", "A\tB\n*-\t*-", "-"}, {"exchange and split", "A\tB\tC\n*x\t*^\t*x", "C,Ba,Bb,A"}, {"exchange across a simultaneous join", "A\tB\tC\tD\n*x\t*v\t*v\t*x", "D,B+C,A"}, {"split one and terminate its neighbor", "A\tB\n*^\t*-\n.\t*^", "Aa,Ab\nAa,Aba,Abb"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := SpinePaths(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := SpinePaths("A\tB\n*v\t.")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := SpinePaths(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
