package bucketdeltas

import (
	"testing"
)

func TestSpecCaseInsensitive(t *testing.T) {
	input := "1:0 INF:0\n1:3 Inf:5"
	got, err := BucketDeltas(input)
	if err != nil {
		t.Fatalf("case insensitive: valid input rejected: %v", err)
	}
	want := "3,2"
	if got != want {
		t.Errorf("case insensitive mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSeriesReset(t *testing.T) {
	input := "0:5 10:8 inf:10\n0:2 10:9 inf:12"
	got, err := BucketDeltas(input)
	if err != nil {
		t.Fatalf("series reset: valid input rejected: %v", err)
	}
	want := "2,7,3"
	if got != want {
		t.Errorf("series reset mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNormal(t *testing.T) {
	input := "2:3 inf:9\n2:4 inf:14"
	got, err := BucketDeltas(input)
	if err != nil {
		t.Fatalf("normal: valid input rejected: %v", err)
	}
	want := "1,4"
	if got != want {
		t.Errorf("normal mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoObservations(t *testing.T) {
	input := "-4:2 inf:4\n-4:2 inf:4"
	got, err := BucketDeltas(input)
	if err != nil {
		t.Fatalf("no observations: valid input rejected: %v", err)
	}
	want := "0,0"
	if got != want {
		t.Errorf("no observations mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNotCumulative(t *testing.T) {
	input := "3:3 inf:2\n3:4 inf:5"
	got, err := BucketDeltas(input)
	if err == nil {
		t.Fatalf("not cumulative: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecDeltaOrder(t *testing.T) {
	input := "1:1 inf:10\n1:5 inf:11"
	got, err := BucketDeltas(input)
	if err == nil {
		t.Fatalf("delta order: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
