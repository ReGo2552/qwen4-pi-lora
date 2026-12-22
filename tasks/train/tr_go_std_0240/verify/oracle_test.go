package xlfdface

import (
	"testing"
)

func TestAdditionalWildcardSize(t *testing.T) {
	input := "-x-f-r-m-n--*-*-75-75-m-40-enc-A"
	got, err := XlfdFace(input)
	if err != nil {
		t.Fatalf("wildcard size: valid input rejected: %v", err)
	}
	want := "f|r|*|*|enc-A"
	if got != want {
		t.Errorf("wildcard size mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadNumber(t *testing.T) {
	input := "-x-f-r-m-n--X-112-75-75-m-40-enc-A"
	got, err := XlfdFace(input)
	if err == nil {
		t.Fatalf("bad number: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalBlankFamily(t *testing.T) {
	input := "-x--r-m-n--9-112-75-75-m-40-enc-A"
	got, err := XlfdFace(input)
	if err == nil {
		t.Fatalf("blank family: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
