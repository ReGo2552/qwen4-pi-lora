package bucketdeltas

import (
	"testing"
)

func TestAdditionalResetFirstNonfinal(t *testing.T) {
	input := "0:10 1:11 inf:12\n0:0 1:20 INF:21"
	got, err := BucketDeltas(input)
	if err != nil {
		t.Fatalf("reset first nonfinal: valid input rejected: %v", err)
	}
	want := "0,20,1"
	if got != want {
		t.Errorf("reset first nonfinal mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMovedEdge(t *testing.T) {
	input := "2:0 inf:0\n3:1 inf:2"
	got, err := BucketDeltas(input)
	if err == nil {
		t.Fatalf("moved edge: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalSingleBin(t *testing.T) {
	input := "inf:9\nINF:4"
	got, err := BucketDeltas(input)
	if err != nil {
		t.Fatalf("single bin: valid input rejected: %v", err)
	}
	want := "4"
	if got != want {
		t.Errorf("single bin mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
