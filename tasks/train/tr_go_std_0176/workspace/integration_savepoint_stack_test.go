package savepointstack

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestSavepointStackAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"case fold", "PUT A 0\nSAVE Hot\nPUT A 1\nBACK hOT", "A=0"}, {"repeat back", "SAVE x\nPUT k a\nBACK x\nPUT m b\nBACK x", ""}, {"release keeps state", "SAVE a\nPUT k V\nRELEASE a", "k=V"}, {"order of keys", "PUT z 2 # check\nPUT A 1", "A=1,z=2"}, {"release shadow does not undo current value", "PUT a 1\nSAVE base\nPUT a 2\nSAVE base\nPUT a 3\nRELEASE base\nBACK base", "a=1"}, {"undoing key creation leaves sibling untouched", "PUT keep yes\nSAVE root\nPUT tmp 1\nPUT keep no\nBACK root\nPUT new 2", "keep=yes,new=2"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := SavepointStack(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := SavepointStack("PUT a 1\nBACK z")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := SavepointStack(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
