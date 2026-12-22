package tenthframe

import (
	"testing"
)

func TestAdditionalLastFrameStrike(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\nX\nX 2 5"
	got, err := TenthFrame(input)
	if err != nil {
		t.Fatalf("last frame strike: valid input rejected: %v", err)
	}
	want := "0 0 0 0 0 0 0 0 22 39"
	if got != want {
		t.Errorf("last frame strike mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalMissingSpareBall(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n6 4"
	got, err := TenthFrame(input)
	if err == nil {
		t.Fatalf("missing spare ball: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalTooMany(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n2 3 4"
	got, err := TenthFrame(input)
	if err == nil {
		t.Fatalf("too many: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestAdditionalCrossTenth(t *testing.T) {
	input := "0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n0 0\n4 6\n5 3"
	got, err := TenthFrame(input)
	if err != nil {
		t.Fatalf("cross tenth: valid input rejected: %v", err)
	}
	want := "0 0 0 0 0 0 0 0 15 23"
	if got != want {
		t.Errorf("cross tenth mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}

func TestFrameGainCanBeZeroAfterPositiveFrame(t *testing.T) {
	r := NewPreviewRoom()
	r.saved["card"] = "7 7 11 11 30 55 60 62 70 93"
	checks := map[int]int{1: 7, 2: 0, 3: 4, 5: 19, 10: 23}
	for frame, want := range checks {
		n, e := r.FrameGain("card", frame)
		if e != nil || n != want {
			t.Errorf("frame %d: %d, %v", frame, n, e)
		}
	}
	if _, e := r.FrameGain("future", 1); e == nil {
		t.Error("absent card accepted")
	}
}
