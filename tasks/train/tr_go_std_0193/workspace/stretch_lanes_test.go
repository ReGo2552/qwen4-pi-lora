package stretchlanes

import (
	"testing"
)

func TestSpecNoMarks(t *testing.T) {
	input := "{\"Samples\":\"...\",\"Target\":2}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("no marks: valid input rejected: %v", err)
	}
	want := "1,2"
	if got != want {
		t.Errorf("no marks mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSplitBands(t *testing.T) {
	input := "{\"Samples\":\"#.##\",\"Target\":6}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("split bands: valid input rejected: %v", err)
	}
	want := "0,1,2,2,3,3"
	if got != want {
		t.Errorf("split bands mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecFixedOnlyFits(t *testing.T) {
	input := "{\"Samples\":\".##.\",\"Target\":2}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("fixed only fits: valid input rejected: %v", err)
	}
	want := "0,3"
	if got != want {
		t.Errorf("fixed only fits mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOneStretch(t *testing.T) {
	input := "{\"Samples\":\".#.\",\"Target\":5}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("one stretch: valid input rejected: %v", err)
	}
	want := "0,1,1,1,2"
	if got != want {
		t.Errorf("one stretch mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoRoom(t *testing.T) {
	input := "{\"Samples\":\"..#\",\"Target\":1}"
	got, err := StretchLanes(input)
	if err == nil {
		t.Fatalf("no room: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecWrongGuide(t *testing.T) {
	input := "{\"Samples\":\"X\",\"Target\":3}"
	got, err := StretchLanes(input)
	if err == nil {
		t.Fatalf("wrong guide: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoTargetPixelsWhenAllPositionsStretch(t *testing.T) {
	input := "{\"Samples\":\"..\",\"Target\":0}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("no target pixels when all positions stretch: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("no target pixels when all positions stretch mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecLandOnFixedCenter(t *testing.T) {
	input := "{\"Samples\":\"##.##\",\"Target\":3}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("land on fixed center: valid input rejected: %v", err)
	}
	want := "1,2,4"
	if got != want {
		t.Errorf("land on fixed center mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecUnevenAllocationAtBothEnds(t *testing.T) {
	input := "{\"Samples\":\"###..#\",\"Target\":9}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("uneven allocation at both ends: valid input rejected: %v", err)
	}
	want := "0,1,1,2,2,3,4,5,5"
	if got != want {
		t.Errorf("uneven allocation at both ends mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOnePixelAllocatedAfterProtectedBorders(t *testing.T) {
	input := "{\"Samples\":\".#.#.\",\"Target\":4}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("one pixel allocated after protected borders: valid input rejected: %v", err)
	}
	want := "0,2,3,4"
	if got != want {
		t.Errorf("one pixel allocated after protected borders mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecTargetExactlyNaturalWidth(t *testing.T) {
	input := "{\"Samples\":\".##.#\",\"Target\":5}"
	got, err := StretchLanes(input)
	if err != nil {
		t.Fatalf("target exactly natural width: valid input rejected: %v", err)
	}
	want := "0,1,2,3,4"
	if got != want {
		t.Errorf("target exactly natural width mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyStripRejectsPositiveTarget(t *testing.T) {
	input := "{\"Samples\":\"\",\"Target\":1}"
	got, err := StretchLanes(input)
	if err == nil {
		t.Fatalf("empty strip rejects positive target: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
