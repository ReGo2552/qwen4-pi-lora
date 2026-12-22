package screenorigin

import (
	"testing"
)

func TestSpecTopRight(t *testing.T) {
	input := "{\"Width\":2,\"Height\":1,\"Descriptor\":48,\"BGR\":\"0000ff00ff00\"}"
	got, err := ScreenOrigin(input)
	if err != nil {
		t.Fatalf("top right: valid input rejected: %v", err)
	}
	want := "00ff00 ff0000"
	if got != want {
		t.Errorf("top right mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBottomLeft(t *testing.T) {
	input := "{\"Width\":1,\"Height\":2,\"Descriptor\":0,\"BGR\":\"ff00000000ff\"}"
	got, err := ScreenOrigin(input)
	if err != nil {
		t.Fatalf("bottom left: valid input rejected: %v", err)
	}
	want := "ff0000/0000ff"
	if got != want {
		t.Errorf("bottom left mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTopLeft(t *testing.T) {
	input := "{\"Width\":1,\"Height\":1,\"Descriptor\":32,\"BGR\":\"abcdef\"}"
	got, err := ScreenOrigin(input)
	if err != nil {
		t.Fatalf("top left: valid input rejected: %v", err)
	}
	want := "efcdab"
	if got != want {
		t.Errorf("top left mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOpposingAxes(t *testing.T) {
	input := "{\"Width\":2,\"Height\":2,\"Descriptor\":16,\"BGR\":\"010101020202030303040404\"}"
	got, err := ScreenOrigin(input)
	if err != nil {
		t.Fatalf("opposing axes: valid input rejected: %v", err)
	}
	want := "040404 030303/020202 010101"
	if got != want {
		t.Errorf("opposing axes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadControl(t *testing.T) {
	input := "{\"Width\":1,\"Height\":1,\"Descriptor\":8,\"BGR\":\"222222\"}"
	got, err := ScreenOrigin(input)
	if err == nil {
		t.Fatalf("bad control: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecShort(t *testing.T) {
	input := "{\"Width\":2,\"Height\":2,\"Descriptor\":0,\"BGR\":\"112233\"}"
	got, err := ScreenOrigin(input)
	if err == nil {
		t.Fatalf("short: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
