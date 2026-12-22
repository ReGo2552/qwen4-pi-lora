package cribbagecore

import (
	"testing"
)

func TestSpecDoubleRun(t *testing.T) {
	input := "2 3 3 4 5"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("double run: valid input rejected: %v", err)
	}
	want := "fifteens=2 pairs=2 runs=8"
	if got != want {
		t.Errorf("double run mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTenAlias(t *testing.T) {
	input := "9 10 J Q K"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("ten alias: valid input rejected: %v", err)
	}
	want := "fifteens=0 pairs=0 runs=5"
	if got != want {
		t.Errorf("ten alias mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFifteens(t *testing.T) {
	input := "5 5 5 5 K"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("fifteens: valid input rejected: %v", err)
	}
	want := "fifteens=16 pairs=12 runs=0"
	if got != want {
		t.Errorf("fifteens mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoPoints(t *testing.T) {
	input := "A 3 7 9 K"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("no points: valid input rejected: %v", err)
	}
	want := "fifteens=0 pairs=0 runs=0"
	if got != want {
		t.Errorf("no points mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFiveCopies(t *testing.T) {
	input := "2 2 2 2 2"
	got, err := CribbageCore(input)
	if err == nil {
		t.Fatalf("five copies: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecShort(t *testing.T) {
	input := "2 3 4"
	got, err := CribbageCore(input)
	if err == nil {
		t.Fatalf("short: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecFourFivesOneTenAndFourTriples(t *testing.T) {
	input := "5 5 5 5 T"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("four fives one ten and four triples: valid input rejected: %v", err)
	}
	want := "fifteens=16 pairs=12 runs=0"
	if got != want {
		t.Errorf("four fives one ten and four triples mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRunMultiplicityFormedByTwoDoubledEnds(t *testing.T) {
	input := "4 4 5 6 6"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("run multiplicity formed by two doubled ends: valid input rejected: %v", err)
	}
	want := "fifteens=8 pairs=4 runs=12"
	if got != want {
		t.Errorf("run multiplicity formed by two doubled ends mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFaceValuesDoNotEraseRankDistances(t *testing.T) {
	input := "9 T j q k"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("face values do not erase rank distances: valid input rejected: %v", err)
	}
	want := "fifteens=0 pairs=0 runs=5"
	if got != want {
		t.Errorf("face values do not erase rank distances mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecAceCannotWrapFromKingToTwo(t *testing.T) {
	input := "Q K A 2 4"
	got, err := CribbageCore(input)
	if err != nil {
		t.Fatalf("ace cannot wrap from king to two: valid input rejected: %v", err)
	}
	want := "fifteens=4 pairs=0 runs=0"
	if got != want {
		t.Errorf("ace cannot wrap from king to two mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnknownFaceToken(t *testing.T) {
	input := "2 3 4 B 6"
	got, err := CribbageCore(input)
	if err == nil {
		t.Fatalf("unknown face token: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
