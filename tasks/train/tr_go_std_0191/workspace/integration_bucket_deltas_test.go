package bucketdeltas

import (
	"testing"
)

// Replaying a known-good document on either side of a rejected one must be deterministic.
func TestBucketDeltasAfterFailure(t *testing.T) {
	type trial struct {
		name   string
		data   string
		output string
	}
	inputs := []trial{{"case insensitive", "1:0 INF:0\n1:3 Inf:5", "3,2"}, {"series reset", "0:5 10:8 inf:10\n0:2 10:9 inf:12", "2,7,3"}, {"normal", "2:3 inf:9\n2:4 inf:14", "1,4"}, {"no observations", "-4:2 inf:4\n-4:2 inf:4", "0,0"}}
	for _, example := range inputs {
		t.Run(example.name, func(t *testing.T) {
			first, err := BucketDeltas(example.data)
			if err != nil || first != example.output {
				t.Fatalf("initial pass: %q, %v", first, err)
			}
			discarded, err := BucketDeltas("3:3 inf:2\n3:4 inf:5")
			if err == nil || discarded != "" {
				t.Fatalf("invalid record: %q, %v", discarded, err)
			}
			next, err := BucketDeltas(example.data)
			if err != nil {
				t.Fatalf("second pass: %v", err)
			}
			if next != first {
				t.Errorf("rejection changed subsequent processing: %q vs %q", next, first)
			}
		})
	}
}
