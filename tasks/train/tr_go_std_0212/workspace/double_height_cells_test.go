package doubleheightcells

import (
	"testing"
)

func TestSpecLastLetterAllowed(t *testing.T) {
	input := "{\"Width\":2,\"Rows\":[[\"DH\",\"Z\"],[\".\",\".\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("last letter allowed: valid input rejected: %v", err)
	}
	want := ".Z\n.z"
	if got != want {
		t.Errorf("last letter allowed mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOccludedCannotPropagate(t *testing.T) {
	input := "{\"Width\":2,\"Rows\":[[\"DH\",\"A\"],[\"DH\",\"B\"],[\".\",\".\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("occluded cannot propagate: valid input rejected: %v", err)
	}
	want := ".A\n.a\n.."
	if got != want {
		t.Errorf("occluded cannot propagate mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecControlBelowGlyph(t *testing.T) {
	input := "{\"Width\":3,\"Rows\":[[\"DH\",\"A\",\".\"],[\".\",\"HIDE\",\"Z\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("control below glyph: valid input rejected: %v", err)
	}
	want := ".A.\n.a."
	if got != want {
		t.Errorf("control below glyph mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNormalRowResets(t *testing.T) {
	input := "{\"Width\":3,\"Rows\":[[\"HIDE\",\"A\",\"A\"],[\"B\",\".\",\"C\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("normal row resets: valid input rejected: %v", err)
	}
	want := "...\nB.C"
	if got != want {
		t.Errorf("normal row resets mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadLength(t *testing.T) {
	input := "{\"Width\":2,\"Rows\":[[\"A\"]]}"
	got, err := DoubleHeightCells(input)
	if err == nil {
		t.Fatalf("bad length: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecUnknownToken(t *testing.T) {
	input := "{\"Width\":2,\"Rows\":[[\"FF\",\"B\"]]}"
	got, err := DoubleHeightCells(input)
	if err == nil {
		t.Fatalf("unknown token: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecControlCellCoveredByTwoStoryLetterStillClearsDoubleMode(t *testing.T) {
	input := "{\"Width\":4,\"Rows\":[[\"DH\",\"A\",\".\",\".\"],[\"DH\",\"SH\",\"B\",\".\"],[\".\",\".\",\"C\",\"Z\"]]}"
	got, err := DoubleHeightCells(input)
	if err != nil {
		t.Fatalf("control cell covered by two story letter still clears double mode: valid input rejected: %v", err)
	}
	want := ".A..\n.aB.\n..CZ"
	if got != want {
		t.Errorf("control cell covered by two story letter still clears double mode mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
