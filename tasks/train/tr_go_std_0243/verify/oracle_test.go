package attributepaths

import (
	"testing"
)

func TestAdditionalSiblings(t *testing.T) {
	input := "[{\"Key\":\"a\",\"Children\":[{\"Key\":\"b\",\"Children\":[{\"Key\":\"c\",\"Text\":\"1\"}]},{\"Key\":\"d\",\"Text\":\"2\"}]}]"
	got, err := AttributePaths(input)
	if err != nil {
		t.Fatalf("siblings: valid input rejected: %v", err)
	}
	want := "a.b.c=1\na.d=2"
	if got != want {
		t.Errorf("siblings mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalEmptyGroups(t *testing.T) {
	input := "[{\"Key\":\"v\",\"Children\":[]}]"
	got, err := AttributePaths(input)
	if err != nil {
		t.Fatalf("empty groups: valid input rejected: %v", err)
	}
	want := ""
	if got != want {
		t.Errorf("empty groups mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
func TestAdditionalLeafWithoutValue(t *testing.T) {
	input := "[{\"Key\":\"z\"}]"
	got, err := AttributePaths(input)
	if err != nil {
		t.Fatalf("leaf without value: valid input rejected: %v", err)
	}
	want := "z="
	if got != want {
		t.Errorf("leaf without value mismatch:\n got %q\nwant %q\ninput %q", got, want, input)
	}
}
