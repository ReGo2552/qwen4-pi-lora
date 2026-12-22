package committedframes

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestCommittedFramesAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"replace before marker", "{\"Base\":[\"a\"],\"Frames\":[{\"Page\":1,\"Value\":\"b\",\"CommitSize\":0},{\"Page\":1,\"Value\":\"c\",\"CommitSize\":1}]}", "c"}, {"drop tail", "{\"Base\":[\"A\",\"B\"],\"Frames\":[{\"Page\":1,\"Value\":\"z\",\"CommitSize\":1},{\"Page\":3,\"Value\":\"Y\",\"CommitSize\":3}]}", "z,-,Y"}, {"uncommitted", "{\"Base\":[\"a\",\"b\"],\"Frames\":[{\"Page\":2,\"Value\":\"c\",\"CommitSize\":0}]}", "a,b"}, {"growth gap", "{\"Base\":[],\"Frames\":[{\"Page\":3,\"Value\":\"Z\",\"CommitSize\":3}]}", "-,-,Z"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := CommittedFrames(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := CommittedFrames("{\"Base\":[\"x\"],\"Frames\":[{\"Page\":0,\"Value\":\"ignored\",\"CommitSize\":0}]}")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := CommittedFrames(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
