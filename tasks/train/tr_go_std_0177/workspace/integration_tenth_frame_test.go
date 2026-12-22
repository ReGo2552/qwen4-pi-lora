package tenthframe

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestTenthFrameAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"perfect", "X\nX\nX\nX\nX\nX\nX\nX\nX\nX X X", "30 60 90 120 150 180 210 240 270 300"}, {"bonus across frames", "10\n2 5\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n", "17 24 24 24 24 24 24 24 24 24"}, {"spare final", "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n4 6 9", "0 0 0 0 0 0 0 0 0 19"}, {"ordinary all", "1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n1 1\n", "2 4 6 8 10 12 14 16 18 20"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := TenthFrame(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := TenthFrame("0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\nX 3 8")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := TenthFrame(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
