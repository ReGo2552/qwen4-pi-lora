package stablefordround

import (
	"testing"
)

func TestSpecRankNotOrder(t *testing.T) {
	input := "{\"Handicap\":1,\"Holes\":[{\"Par\":4,\"Index\":2,\"Gross\":4},{\"Par\":4,\"Index\":1,\"Gross\":4}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("rank not order: valid input rejected: %v", err)
	}
	want := "2,3:5"
	if got != want {
		t.Errorf("rank not order mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPickup(t *testing.T) {
	input := "{\"Handicap\":3,\"Holes\":[{\"Par\":4,\"Index\":1,\"Gross\":0}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("pickup: valid input rejected: %v", err)
	}
	want := "0:0"
	if got != want {
		t.Errorf("pickup mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMultipleCircuits(t *testing.T) {
	input := "{\"Handicap\":5,\"Holes\":[{\"Par\":3,\"Index\":2,\"Gross\":5},{\"Par\":3,\"Index\":1,\"Gross\":5}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("multiple circuits: valid input rejected: %v", err)
	}
	want := "2,3:5"
	if got != want {
		t.Errorf("multiple circuits mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFloor(t *testing.T) {
	input := "{\"Handicap\":0,\"Holes\":[{\"Par\":5,\"Index\":1,\"Gross\":10}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("floor: valid input rejected: %v", err)
	}
	want := "0:0"
	if got != want {
		t.Errorf("floor mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDuplicate(t *testing.T) {
	input := "{\"Handicap\":1,\"Holes\":[{\"Par\":4,\"Index\":1,\"Gross\":4},{\"Par\":4,\"Index\":1,\"Gross\":3}]}"
	got, err := StablefordRound(input)
	if err == nil {
		t.Fatalf("duplicate: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecEmpty(t *testing.T) {
	input := "{\"Handicap\":2,\"Holes\":[]}"
	got, err := StablefordRound(input)
	if err == nil {
		t.Fatalf("empty: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecSpareStrokesInCourseIndexOrder(t *testing.T) {
	input := "{\"Handicap\":5,\"Holes\":[{\"Par\":4,\"Index\":3,\"Gross\":7},{\"Par\":3,\"Index\":1,\"Gross\":7},{\"Par\":5,\"Index\":4,\"Gross\":0},{\"Par\":3,\"Index\":2,\"Gross\":2}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("spare strokes in course index order: valid input rejected: %v", err)
	}
	want := "0,0,0,4:4"
	if got != want {
		t.Errorf("spare strokes in course index order mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoAllowanceMultipleEagles(t *testing.T) {
	input := "{\"Handicap\":0,\"Holes\":[{\"Par\":5,\"Index\":1,\"Gross\":3},{\"Par\":5,\"Index\":2,\"Gross\":3}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("no allowance multiple eagles: valid input rejected: %v", err)
	}
	want := "4,4:8"
	if got != want {
		t.Errorf("no allowance multiple eagles mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPickedUpDespiteAllowanceOfSeveralStrokes(t *testing.T) {
	input := "{\"Handicap\":11,\"Holes\":[{\"Par\":4,\"Index\":2,\"Gross\":0},{\"Par\":5,\"Index\":1,\"Gross\":6}]}"
	got, err := StablefordRound(input)
	if err != nil {
		t.Fatalf("picked up despite allowance of several strokes: valid input rejected: %v", err)
	}
	want := "0,7:7"
	if got != want {
		t.Errorf("picked up despite allowance of several strokes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNonpositivePar(t *testing.T) {
	input := "{\"Handicap\":0,\"Holes\":[{\"Par\":0,\"Index\":1,\"Gross\":4}]}"
	got, err := StablefordRound(input)
	if err == nil {
		t.Fatalf("nonpositive par: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
