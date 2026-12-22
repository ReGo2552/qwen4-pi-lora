package cribbagecore

import (
	"testing"
)

func TestAdditionalFaces(t *testing.T) {
	input := "t j q k a"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("faces: valid input rejected: %v", err)
	}
	want := "fifteens=0 pairs=0 runs=4"
	if got != want {
		t.Errorf("faces mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalTripleRun(t *testing.T) {
	input := "3 3 3 4 5"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("triple run: valid input rejected: %v", err)
	}
	want := "fifteens=6 pairs=6 runs=9"
	if got != want {
		t.Errorf("triple run mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalPairCluster(t *testing.T) {
	input := "4 4 5 5 6"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("pair cluster: valid input rejected: %v", err)
	}
	want := "fifteens=8 pairs=4 runs=12"
	if got != want {
		t.Errorf("pair cluster mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadFace(t *testing.T) {
	input := "1 2 3 4 Q"
	got, err := CribbageCore(input)
	if err == nil {
		t.Fatalf("bad face: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
