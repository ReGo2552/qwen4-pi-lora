package fielddominance

import (
	"testing"
)

func TestAdditionalLiteralDashAsNamedField(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"x\",\"Depth\":0,\"Tag\":\"-,\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("literal dash as named field: valid input rejected: %v", err)
	}
	want := "-=0"
	if got != want {
		t.Errorf("literal dash as named field mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalTwoNames(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"B\",\"Depth\":1,\"Tag\":\"\",\"Exported\":true},{\"Name\":\"A\",\"Depth\":0,\"Tag\":\"\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("two names: valid input rejected: %v", err)
	}
	want := "A=1,B=0"
	if got != want {
		t.Errorf("two names mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalHiddenTagged(t *testing.T) {
	input := "{\"Fields\":[{\"Name\":\"X\",\"Depth\":0,\"Tag\":\"A\",\"Exported\":false},{\"Name\":\"A\",\"Depth\":2,\"Tag\":\"\",\"Exported\":true}]}"
	got, err := FieldDominance(input)
	if err != nil {
		t.Fatalf("hidden tagged: valid input rejected: %v", err)
	}
	want := "A=1"
	if got != want {
		t.Errorf("hidden tagged mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
