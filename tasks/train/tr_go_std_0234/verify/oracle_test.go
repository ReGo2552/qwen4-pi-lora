package speakerslots

import (
	"testing"
)

func TestAdditionalTopRear(t *testing.T) {
	input := "2 20002\nTBR FR FL"
	got, err := SpeakerSlots(input)
	if err != nil {
		t.Fatalf("top rear: valid input rejected: %v", err)
	}
	want := "2,1,-"
	if got != want {
		t.Errorf("top rear mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalFrontSix(t *testing.T) {
	input := "6 3f\nLFE BR"
	got, err := SpeakerSlots(input)
	if err != nil {
		t.Fatalf("front six: valid input rejected: %v", err)
	}
	want := "4,6"
	if got != want {
		t.Errorf("front six mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalUnsupportedBit(t *testing.T) {
	input := "1 08000000\nFL"
	got, err := SpeakerSlots(input)
	if err == nil {
		t.Fatalf("unsupported bit: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
