package latesttable

import (
	"testing"
)

func TestAdditionalIndependentParents(t *testing.T) {
	input := "[[a]]\n[[b]]\n[[a.x]]\nk=\"v\"\n[[b.x]]\nk=\"w\""
	got, err := LatestTable(input)
	if err != nil {
		t.Fatalf("independent parents: valid input rejected: %v", err)
	}
	want := "a[0].x[0].k=v\nb[0].x[0].k=w"
	if got != want {
		t.Errorf("independent parents mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadName(t *testing.T) {
	input := "[[ p. ]]"
	got, err := LatestTable(input)
	if err == nil {
		t.Fatalf("bad name: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalBeforeHeader(t *testing.T) {
	input := "a=\"xyz\""
	got, err := LatestTable(input)
	if err == nil {
		t.Fatalf("before header: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
