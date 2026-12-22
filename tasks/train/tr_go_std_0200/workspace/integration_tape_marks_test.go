package tapemarks

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestTapeMarksAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"empty file", "A | | B\nFSF 1\nREAD\nREAD", "EOF B"}, {"skip one file", "a b | c\nFSF 1\nREAD", "c"}, {"rewind across mark", "a | b\nREAD\nREAD\nBSR 1\nREAD\nREAD", "a EOF EOF b"}, {"end stays", "a\nFSF 9\nREAD\nREAD\nREW\nREAD", "EOT EOT a"}, {"blank tape", "\nREAD", "EOT"}, {"backspace two records including a mark", "a | b | c\nFSF 2\nBSR 2\nREAD\nREAD\nREAD", "b EOF c"}, {"file skip includes empty file", "| | | q\nFSF 2\nREAD\nREAD", "EOF q"}, {"backspace at origin saturates", "one\nBSR 99\nREAD\nREAD\nBSR 1\nREAD", "one EOT one"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := TapeMarks(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := TapeMarks("a\nBSR -1")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := TapeMarks(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
