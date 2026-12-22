package doubleoutvisit

import (
	"testing"
)

func TestSpecBullCheckout(t *testing.T) {
	input := "50\nDB"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("bull checkout: valid input rejected: %v", err)
	}
	want := "0"
	if got != want {
		t.Errorf("bull checkout mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRollbackWholeVisit(t *testing.T) {
	input := "40\nS5 T12 MISS\nD20"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("rollback whole visit: valid input rejected: %v", err)
	}
	want := "40,0"
	if got != want {
		t.Errorf("rollback whole visit mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrdinaryVisit(t *testing.T) {
	input := "80\nT20 S4\nD8"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("ordinary visit: valid input rejected: %v", err)
	}
	want := "16,0"
	if got != want {
		t.Errorf("ordinary visit mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSingleBull(t *testing.T) {
	input := "60\nSB MISS"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("single bull: valid input rejected: %v", err)
	}
	want := "35"
	if got != want {
		t.Errorf("single bull mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnknownThrow(t *testing.T) {
	input := "20\nD1 Z20"
	got, err := DoubleOutVisit(input)
	if err == nil {
		t.Fatalf("unknown throw: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecVisitAfterFinish(t *testing.T) {
	input := "2\nD1\nMISS"
	got, err := DoubleOutVisit(input)
	if err == nil {
		t.Fatalf("visit after finish: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecBustThenTwoDartCheckout(t *testing.T) {
	input := "64\nT20 S3\nD16 D16"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("bust then two dart checkout: valid input rejected: %v", err)
	}
	want := "64,0"
	if got != want {
		t.Errorf("bust then two dart checkout mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBullOvershootAfterScoring(t *testing.T) {
	input := "47\nT7 DB\nS7 D20"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("bull overshoot after scoring: valid input rejected: %v", err)
	}
	want := "47,0"
	if got != want {
		t.Errorf("bull overshoot after scoring mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecThreeMissesConsumeVisitButNoScore(t *testing.T) {
	input := "51\nMISS MISS MISS\nS1 DB"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("three misses consume visit but no score: valid input rejected: %v", err)
	}
	want := "51,0"
	if got != want {
		t.Errorf("three misses consume visit but no score mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecInvalidInputInRemainderOfBust(t *testing.T) {
	input := "4\nT20 nonsense"
	got, err := DoubleOutVisit(input)
	if err == nil {
		t.Fatalf("invalid input in remainder of bust: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecValidRemainderAfterWinIgnored(t *testing.T) {
	input := "12\nD6 T20 SB"
	got, err := DoubleOutVisit(input)
	if err != nil {
		t.Fatalf("valid remainder after win ignored: valid input rejected: %v", err)
	}
	want := "0"
	if got != want {
		t.Errorf("valid remainder after win ignored mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
