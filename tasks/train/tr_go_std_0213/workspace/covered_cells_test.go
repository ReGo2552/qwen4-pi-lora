package coveredcells

import (
	"testing"
)

func TestSpecDefaults(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":0,\"Cells\":[{\"Value\":\"A\",\"Repeat\":0,\"Span\":0,\"Covered\":false},{\"Value\":\"B\",\"Repeat\":0,\"Span\":0,\"Covered\":false}]}]}"
	got, err := CoveredCells(input)
	if err != nil {
		t.Fatalf("defaults: valid input rejected: %v", err)
	}
	want := "[[\"A\",\"B\"]]"
	if got != want {
		t.Errorf("defaults mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecThreeColumns(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"X\",\"Repeat\":1,\"Span\":3,\"Covered\":false},{\"Value\":\"\",\"Repeat\":2,\"Span\":0,\"Covered\":true},{\"Value\":\"Y\",\"Repeat\":1,\"Span\":0,\"Covered\":false}]}]}"
	got, err := CoveredCells(input)
	if err != nil {
		t.Fatalf("three columns: valid input rejected: %v", err)
	}
	want := "[[\"X\",\"\",\"\",\"Y\"]]"
	if got != want {
		t.Errorf("three columns mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecRepeatRow(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":2,\"Cells\":[{\"Value\":\"a\",\"Repeat\":2,\"Span\":1,\"Covered\":false}]}]}"
	got, err := CoveredCells(input)
	if err != nil {
		t.Fatalf("repeat row: valid input rejected: %v", err)
	}
	want := "[[\"a\",\"a\"],[\"a\",\"a\"]]"
	if got != want {
		t.Errorf("repeat row mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptySheet(t *testing.T) {
	input := "{\"Rows\":[]}"
	got, err := CoveredCells(input)
	if err != nil {
		t.Fatalf("empty sheet: valid input rejected: %v", err)
	}
	want := "[]"
	if got != want {
		t.Errorf("empty sheet mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMissingCovered(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"x\",\"Repeat\":1,\"Span\":2,\"Covered\":false}]}]}"
	got, err := CoveredCells(input)
	if err == nil {
		t.Fatalf("missing covered: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecOrphanCover(t *testing.T) {
	input := "{\"Rows\":[{\"Repeat\":1,\"Cells\":[{\"Value\":\"\",\"Repeat\":1,\"Span\":0,\"Covered\":true}]}]}"
	got, err := CoveredCells(input)
	if err == nil {
		t.Fatalf("orphan cover: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
