package stablefordround

import (
	"testing"
)

func TestAdditionalScratchedIndex(t *testing.T) {
	input := "{\"Handicap\":2,\"Holes\":[{\"Par\":4,\"Index\":2,\"Gross\":0},{\"Par\":3,\"Index\":1,\"Gross\":4},{\"Par\":3,\"Index\":3,\"Gross\":3}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("scratched index: valid input rejected: %v", err)
	}
	want := "0,2,2:4"
	if got != want {
		t.Errorf("scratched index mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOneHole(t *testing.T) {
	input := "{\"Handicap\":0,\"Holes\":[{\"Par\":5,\"Index\":1,\"Gross\":3}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("one hole: valid input rejected: %v", err)
	}
	want := "4:4"
	if got != want {
		t.Errorf("one hole mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalInvalidRank(t *testing.T) {
	input := "{\"Handicap\":0,\"Holes\":[{\"Par\":4,\"Index\":0,\"Gross\":4}]}"
	got, err := StablefordRound(input)
	if err == nil {
		t.Fatalf("invalid rank: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
