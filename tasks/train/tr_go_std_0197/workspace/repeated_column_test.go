package repeatedcolumn

import (
	"testing"
)

func TestSpecFourShapes(t *testing.T) {
	input := "{\"Levels\":[[0,0,0],[0,1,0],[0,2,0],[0,3,0]]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("four shapes: valid input rejected: %v", err)
	}
	want := "[null,[],[null],[0]]"
	if got != want {
		t.Errorf("four shapes mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecMiddleNull(t *testing.T) {
	input := "{\"Levels\":[[0,3,9],[1,2,0],[1,3,-2]]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("middle null: valid input rejected: %v", err)
	}
	want := "[[9,null,-2]]"
	if got != want {
		t.Errorf("middle null mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecStartsWithNullElement(t *testing.T) {
	input := "{\"Levels\":[[0,2,0],[1,3,1]]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("starts with null element: valid input rejected: %v", err)
	}
	want := "[[null,1]]"
	if got != want {
		t.Errorf("starts with null element mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyFile(t *testing.T) {
	input := "{\"Levels\":[]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("empty file: valid input rejected: %v", err)
	}
	want := "[]"
	if got != want {
		t.Errorf("empty file mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecOrphanRepeat(t *testing.T) {
	input := "{\"Levels\":[[1,3,0]]}"
	got, err := RepeatedColumn(input)
	if err == nil {
		t.Fatalf("orphan repeat: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecNoElementToContinue(t *testing.T) {
	input := "{\"Levels\":[[0,1,0],[1,3,0]]}"
	got, err := RepeatedColumn(input)
	if err == nil {
		t.Fatalf("no element to continue: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecSingleNullThenRepeatedEmptyRows(t *testing.T) {
	input := "{\"Levels\":[[0,2,0],[0,1,0],[0,1,0]]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("single null then repeated empty rows: valid input rejected: %v", err)
	}
	want := "[[null],[],[]]"
	if got != want {
		t.Errorf("single null then repeated empty rows mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecPopulatedRowWithTrailingExplicitNulls(t *testing.T) {
	input := "{\"Levels\":[[0,3,-7],[1,2,0],[1,2,0],[0,0,0]]}"
	got, err := RepeatedColumn(input)
	if err != nil {
		t.Fatalf("populated row with trailing explicit nulls: valid input rejected: %v", err)
	}
	want := "[[-7,null,null],null]"
	if got != want {
		t.Errorf("populated row with trailing explicit nulls mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecEmptyMarkerAfterMaterializedElementRejected(t *testing.T) {
	input := "{\"Levels\":[[0,3,0],[1,1,0]]}"
	got, err := RepeatedColumn(input)
	if err == nil {
		t.Fatalf("empty marker after materialized element rejected: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
func TestSpecFirstRepeatCannotOpenAList(t *testing.T) {
	input := "{\"Levels\":[[1,2,0]]}"
	got, err := RepeatedColumn(input)
	if err == nil {
		t.Fatalf("first repeat cannot open a list: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
