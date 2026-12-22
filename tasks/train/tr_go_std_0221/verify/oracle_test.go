package fieldlocations

import (
	"testing"
)

func TestAdditionalBlankPhysical(t *testing.T) {
	input := "\n\nx,y"
	got, err := FieldLocations(input)
	if err != nil {
		t.Fatalf("blank physical: valid input rejected: %v", err)
	}
	want := "3:1,3:3"
	if got != want {
		t.Errorf("blank physical mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalSolo(t *testing.T) {
	input := "x"
	got, err := FieldLocations(input)
	if err != nil {
		t.Fatalf("solo: valid input rejected: %v", err)
	}
	want := "1:1"
	if got != want {
		t.Errorf("solo mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalNewFieldOnSecondLine(t *testing.T) {
	input := "\"x\ny\","
	got, err := FieldLocations(input)
	if err != nil {
		t.Fatalf("new field on second line: valid input rejected: %v", err)
	}
	want := "1:1,2:4"
	if got != want {
		t.Errorf("new field on second line mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
