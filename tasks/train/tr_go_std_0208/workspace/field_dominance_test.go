package fielddominance

import (
	"testing"
)

func TestSpecTagOptionsAreNotAName(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"A\",\"Depth\":1,\"Tag\":\",omitempty\",\"Exported\":true},{\"Name\":\"Z\",\"Depth\":1,\"Tag\":\"A\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("tag options are not a name: valid input rejected: %v", err)
	}
	want := "A=1"
	if got != want {
		t.Errorf("tag options are not a name mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecShallowerFieldWins(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"Cap\",\"Depth\":2,\"Tag\":\"x\",\"Exported\":true},{\"Name\":\"Near\",\"Depth\":1,\"Tag\":\"x\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("shallower field wins: valid input rejected: %v", err)
	}
	want := "x=1"
	if got != want {
		t.Errorf("shallower field wins mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecConflictHidesDeeper(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"A\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true},{\"Name\":\"A\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true},{\"Name\":\"v\",\"Depth\":2,\"Tag\":\"A\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("conflict hides deeper: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("conflict hides deeper mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecSkipOmitted(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"X\",\"Depth\":0,\"Tag\":\"-\",\"Exported\":true},{\"Name\":\"Q\",\"Depth\":0,\"Tag\":\"ok\",\"Exported\":false},{\"Name\":\"Visible\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("skip omitted: valid input rejected: %v", err)
	}
	want := "Visible=2"
	if got != want {
		t.Errorf("skip omitted mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecNoFields(t *testing.T) {
	input := "{\"Fields\":[]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("no fields: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("no fields mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestSpecBadDepth(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"X\",\"Depth\":-1,\"Tag\":\"\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err == nil {
		t.Fatalf("bad depth: unexpectedly accepted input %q, returned %q", input, got)
	}
	if got != "" {
		t.Errorf("error left partial result: %q", got)
	}
}
