package alternativelinks

import (
	"testing"
)

func TestAdditionalSwitchToAuto(t *testing.T) {
	input := "INSTALL a 3\nINSTALL b 2\nPICK b\nAUTO\nSHOW"
	got, err := AlternativeLinks(input)
	if err != nil {
		t.Fatalf("switch to auto: valid input rejected: %v", err)
	}
	want := "auto:a"
	if got != want {
		t.Errorf("switch to auto mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalLinkOrder(t *testing.T) {
	input := "INSTALL a 1 z=3 a=4\nSHOW"
	got, err := AlternativeLinks(input)
	if err != nil {
		t.Fatalf("link order: valid input rejected: %v", err)
	}
	want := "auto:a a=4 z=3"
	if got != want {
		t.Errorf("link order mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalRemoveAbsent(t *testing.T) {
	input := "REMOVE ghost"
	got, err := AlternativeLinks(input)
	if err == nil {
		t.Fatalf("remove absent: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
