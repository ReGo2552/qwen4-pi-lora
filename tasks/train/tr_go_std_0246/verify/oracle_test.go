package marketrowsums

import (
	"testing"
)

func TestAdditionalNegativeDiagonalGeneral(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer general\n2 1 1\n1 1 -11"
	got, err := MarketRowSums(input)
	if err != nil {
		t.Fatalf("negative diagonal general: valid input rejected: %v", err)
	}
	want := "-11,0"
	if got != want {
		t.Errorf("negative diagonal general mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUpperTriangleRejected(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer symmetric\n2 2 1\n1 2 8"
	got, err := MarketRowSums(input)
	if err == nil {
		t.Fatalf("upper triangle rejected: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalEmptySkew(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer skew-symmetric\n2 2 0"
	got, err := MarketRowSums(input)
	if err != nil {
		t.Fatalf("empty skew: valid input rejected: %v", err)
	}
	want := "0,0"
	if got != want {
		t.Errorf("empty skew mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalOneSkewElement(t *testing.T) {
	input := "%%MatrixMarket matrix coordinate integer skew-symmetric\n2 2 1\n2 1 -2"
	got, err := MarketRowSums(input)
	if err != nil {
		t.Fatalf("one skew element: valid input rejected: %v", err)
	}
	want := "2,-2"
	if got != want {
		t.Errorf("one skew element mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
