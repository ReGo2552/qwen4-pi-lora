package screenorigin

import (
	"testing"
)

func TestAdditionalUppercaseSamples(t *testing.T) {
	input := "{\"Width\":1,\"Height\":1,\"Descriptor\":16,\"BGR\":\"FE00BA\"}"
	got, err := ScreenOrigin(input)
	if err != nil {
		t.Fatalf("uppercase samples: valid input rejected: %v", err)
	}
	want := "ba00fe"
	if got != want {
		t.Errorf("uppercase samples mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalBadDigits(t *testing.T) {
	input := "{\"Width\":1,\"Height\":1,\"Descriptor\":0,\"BGR\":\"ZZ1111\"}"
	got, err := ScreenOrigin(input)
	if err == nil {
		t.Fatalf("bad digits: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTwoRowsRight(t *testing.T) {
	input := "{\"Width\":1,\"Height\":2,\"Descriptor\":16,\"BGR\":\"001122334455\"}"
	got, err := ScreenOrigin(input)
	if err != nil {
		t.Fatalf("two rows right: valid input rejected: %v", err)
	}
	want := "554433/221100"
	if got != want {
		t.Errorf("two rows right mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
