package marketrowsums

import (
	"testing"
)

func TestSpecSignedMirror(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer skew-symmetric\n3 3 2\n2 1 4\n3 2 -7"
	got, err := MarketRowSums(input)
	if err != nil {
		t.Fatalf("signed mirror: valid input rejected: %v", err)
	}
	want := "-4,11,-7"
	if got != want {
		t.Errorf("signed mirror mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDiagonalOnce(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer symmetric\n2 2 2\n1 1 7\n2 1 3"
	got, err := MarketRowSums(input)
	if err != nil {
		t.Fatalf("diagonal once: valid input rejected: %v", err)
	}
	want := "10,3"
	if got != want {
		t.Errorf("diagonal once mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecDuplicates(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer general\n% note\n2 3 2\n1 3 5\n1 3 -2"
	got, err := MarketRowSums(input)
	if err != nil {
		t.Fatalf("duplicates: valid input rejected: %v", err)
	}
	want := "3,0"
	if got != want {
		t.Errorf("duplicates mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecForbiddenSkewDiagonal(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer skew-symmetric\n1 1 1\n1 1 3"
	got, err := MarketRowSums(input)
	if err == nil {
		t.Fatalf("forbidden skew diagonal: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
